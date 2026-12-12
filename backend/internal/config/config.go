// Package config loads runtime configuration from environment variables.
package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port       string
	CORSOrigin string // frontend origin allowed to call the API

	// Supabase. The secret key must only ever be used by the backend.
	SupabaseURL            string
	SupabasePublishableKey string
	SupabaseSecretKey      string
	SupabaseJWKSURL        string

	OdooURL    string
	OdooDB     string
	OdooUser   string
	OdooAPIKey string
}

// Load reads configuration from the environment, after loading a local
// .env file if one exists. Variables already set in the environment win.
func Load() Config {
	loadDotEnv(".env")
	return Config{
		Port:                   get("PORT", "8080"),
		CORSOrigin:             get("CORS_ORIGIN", "http://localhost:3000"),
		SupabaseURL:            strings.TrimRight(os.Getenv("SUPABASE_URL"), "/"),
		SupabasePublishableKey: os.Getenv("SUPABASE_PUBLISHABLE_KEY"),
		SupabaseSecretKey:      os.Getenv("SUPABASE_SECRET_KEY"),
		SupabaseJWKSURL:        os.Getenv("SUPABASE_JWKS_URL"),
		OdooURL:                os.Getenv("ODOO_URL"),
		OdooDB:                 os.Getenv("ODOO_DB"),
		OdooUser:               os.Getenv("ODOO_USER"),
		OdooAPIKey:             os.Getenv("ODOO_API_KEY"),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, set := os.LookupEnv(key); !set {
			_ = os.Setenv(key, val)
		}
	}
}
