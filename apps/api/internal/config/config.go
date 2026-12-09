package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

type Config struct {
	Env             string
	HTTPAddr        string
	MongoURI        string
	MongoDB         string
	JWTSecret       []byte
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	CORSOrigins     []string
	CookieSecure    bool
	EnabledModules  []string
	DefaultCurrency string
	DefaultTimezone string

	BootstrapOwnerUsername string
	BootstrapOwnerPassword string
	BootstrapOwnerName     string
}

func Load() (Config, error) {
	c := Config{
		Env:             env("APP_ENV", "development"),
		HTTPAddr:        env("HTTP_ADDR", ":"+env("PORT", "8080")), // hosts such as Render set PORT
		MongoURI:        env("MONGO_URI", "mongodb://127.0.0.1:27017/?replicaSet=rs0"),
		MongoDB:         env("MONGO_DB", "pos"),
		JWTSecret:       []byte(os.Getenv("JWT_SECRET")),
		CORSOrigins:     list(env("CORS_ORIGINS", "http://localhost:5173")),
		EnabledModules:  list(os.Getenv("ENABLED_MODULES")),
		DefaultCurrency: env("DEFAULT_CURRENCY", "PHP"),
		DefaultTimezone: env("DEFAULT_TIMEZONE", "Asia/Manila"),

		BootstrapOwnerUsername: os.Getenv("BOOTSTRAP_OWNER_USERNAME"),
		BootstrapOwnerPassword: os.Getenv("BOOTSTRAP_OWNER_PASSWORD"),
		BootstrapOwnerName:     env("BOOTSTRAP_OWNER_NAME", "Owner"),
	}
	c.CookieSecure = c.Env != "development"

	var err error
	if c.AccessTTL, err = time.ParseDuration(env("ACCESS_TOKEN_TTL", "15m")); err != nil {
		return c, errors.New("ACCESS_TOKEN_TTL: " + err.Error())
	}
	if c.RefreshTTL, err = time.ParseDuration(env("REFRESH_TOKEN_TTL", "720h")); err != nil {
		return c, errors.New("REFRESH_TOKEN_TTL: " + err.Error())
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET must be set and at least 32 bytes long")
	}
	if c.BootstrapOwnerPassword != "" && len(c.BootstrapOwnerPassword) < 10 {
		return c, errors.New("BOOTSTRAP_OWNER_PASSWORD must be at least 10 characters")
	}
	return c, nil
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func list(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
