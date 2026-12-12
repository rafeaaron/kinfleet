// Package supabase is the backend's only gateway to Supabase.
// Clients (web, mobile) never talk to Supabase directly.
package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	url            string
	publishableKey string
	secretKey      string
	jwksURL        string
	http           *http.Client
}

type Options struct {
	URL            string
	PublishableKey string
	SecretKey      string
	JWKSURL        string
}

func New(o Options) *Client {
	return &Client{
		url:            o.URL,
		publishableKey: o.PublishableKey,
		secretKey:      o.SecretKey,
		jwksURL:        o.JWKSURL,
		http:           &http.Client{Timeout: 8 * time.Second},
	}
}

// Configured reports whether the settings needed to reach Supabase are present.
func (c *Client) Configured() bool {
	return c != nil && c.url != "" && c.publishableKey != "" && c.secretKey != ""
}

// Ping checks that Supabase Auth answers and that the signing keys are published.
func (c *Client) Ping(ctx context.Context) error {
	if !c.Configured() {
		return errors.New("supabase is not configured")
	}

	if err := c.get(ctx, c.url+"/auth/v1/health", c.publishableKey, nil); err != nil {
		return fmt.Errorf("auth health: %w", err)
	}

	if err := c.get(ctx, c.url+"/rest/v1/", c.secretKey, nil); err != nil {
		return fmt.Errorf("rest with secret key: %w", err)
	}

	if c.jwksURL != "" {
		var jwks struct {
			Keys []json.RawMessage `json:"keys"`
		}
		if err := c.get(ctx, c.jwksURL, "", &jwks); err != nil {
			return fmt.Errorf("jwks: %w", err)
		}
		if len(jwks.Keys) == 0 {
			return errors.New("jwks: no signing keys published")
		}
	}
	return nil
}

// REST sends a request to PostgREST using the secret key (bypasses RLS).
// path is relative to /rest/v1, for example "/vehicles?select=*".
// The caller must close the response body.
func (c *Client) REST(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	if !c.Configured() {
		return nil, errors.New("supabase is not configured")
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url+"/rest/v1"+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", c.secretKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.http.Do(req)
}

func (c *Client) get(ctx context.Context, url, apiKey string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if apiKey != "" {
		req.Header.Set("apikey", apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}
