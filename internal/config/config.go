package config

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr         string
	DBDSN        string
	CookieSecure bool
}

func Load() (Config, error) {
	_ = godotenv.Load() // baca .env jika ada

	cfg := Config{
		Addr:  getEnv("ADDR", ":8080"),
		DBDSN: os.Getenv("DB_DSN"),
		// Nilai environment dibaca tanpa membedakan huruf besar/kecil,
		// supaya COOKIE_SECURE=True juga diaktifkan.
		CookieSecure: strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "true"),
	}
	if cfg.DBDSN == "" {
		return cfg, errors.New("DB_DSN belum di-set (cek file .env)")
	}
	if !cfg.CookieSecure {
		log.Println("peringatan: COOKIE_SECURE=false, cookie session dikirim tanpa HTTPS. Aktifkan saat aplikasi dijalankan di production.")
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
