package supabase

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func fakeSupabase(t *testing.T, jwks string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("apikey") != "pub" {
			http.Error(w, "no key", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(jwks))
	})
	mux.HandleFunc("/rest/v1/{table...}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("apikey") != "sec" {
			http.Error(w, "no key", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`[]`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestPing(t *testing.T) {
	good := fakeSupabase(t, `{"keys":[{"kid":"a"}]}`)
	empty := fakeSupabase(t, `{"keys":[]}`)

	cases := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{"ok", Options{good.URL, "pub", "sec", good.URL + "/jwks"}, false},
		{"wrong publishable key", Options{good.URL, "bad", "sec", good.URL + "/jwks"}, true},
		{"wrong secret key", Options{good.URL, "pub", "bad", good.URL + "/jwks"}, true},
		{"no signing keys", Options{empty.URL, "pub", "sec", empty.URL + "/jwks"}, true},
		{"not configured", Options{}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := New(tc.opts).Ping(context.Background())
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestREST(t *testing.T) {
	srv := fakeSupabase(t, `{"keys":[{"kid":"a"}]}`)
	c := New(Options{srv.URL, "pub", "sec", ""})

	resp, err := c.REST(context.Background(), http.MethodGet, "/vehicles?select=*", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}
