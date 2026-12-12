package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rafeaaron/kinfleet/backend/internal/config"
	"github.com/rafeaaron/kinfleet/backend/internal/httpapi"
	"github.com/rafeaaron/kinfleet/backend/internal/supabase"
)

func main() {
	cfg := config.Load()

	sb := supabase.New(supabase.Options{
		URL:            cfg.SupabaseURL,
		PublishableKey: cfg.SupabasePublishableKey,
		SecretKey:      cfg.SupabaseSecretKey,
		JWKSURL:        cfg.SupabaseJWKSURL,
	})
	var db httpapi.Pinger
	if sb.Configured() {
		db = sb
	} else {
		log.Println("warning: Supabase is not configured; /health/supabase will report unavailable")
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.WithCORS(cfg.CORSOrigin, httpapi.NewRouter(db)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("kinfleet backend listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
