// Package config loads runtime configuration from environment variables.
package config

import "os"

type Config struct {
	Port        string
	CORSOrigin  string // frontend origin allowed to call the API
	DatabaseURL string // Supabase Postgres connection string
	OdooURL     string
	OdooDB      string
	OdooUser    string
	OdooAPIKey  string
}

func Load() Config {
	return Config{
		Port:        get("PORT", "8080"),
		CORSOrigin:  get("CORS_ORIGIN", "http://localhost:3000"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		OdooURL:     os.Getenv("ODOO_URL"),
		OdooDB:      os.Getenv("ODOO_DB"),
		OdooUser:    os.Getenv("ODOO_USER"),
		OdooAPIKey:  os.Getenv("ODOO_API_KEY"),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
