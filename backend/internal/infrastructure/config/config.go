// Package config is the only place that reads environment variables.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Config is the validated application configuration.
type Config struct {
	DatabaseURL         string
	JWTSigningKey       []byte
	MasterEncryptionKey []byte
	SMTP                SMTP
	SeedAdmin           SeedAdmin
	Location            *time.Location
	// AppBaseURL is where Users open the web app. One-time links start with it.
	AppBaseURL           string
	InvitationLinkTTL    time.Duration
	PasswordResetLinkTTL time.Duration
}

// SMTP is optional: an empty Host turns email off.
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// SeedAdmin is the Admin account created at startup when Enabled.
type SeedAdmin struct {
	Enabled  bool
	Email    string
	Password string
}

const (
	minJWTKeyBytes = 32
	masterKeyBytes = 32 // AES-256
)

// Load reads and validates the configuration. It reports every problem at once
// and never puts a value into the error, because values may be secrets.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	fail := func(name, problem string) {
		errs = append(errs, fmt.Errorf("%s %s", name, problem))
	}
	required := func(name string) string {
		value := getenv(name)
		if value == "" {
			fail(name, "is required")
		}
		return value
	}
	lifetime := func(name string, fallback time.Duration) time.Duration {
		value := getenv(name)
		if value == "" {
			return fallback
		}
		d, err := time.ParseDuration(value)
		if err != nil || d <= 0 {
			fail(name, "must be a positive duration such as 24h")
		}
		return d
	}

	cfg := Config{
		DatabaseURL:          required("DATABASE_URL"),
		InvitationLinkTTL:    lifetime("INVITATION_LINK_TTL", 7*24*time.Hour),
		PasswordResetLinkTTL: lifetime("PASSWORD_RESET_LINK_TTL", 24*time.Hour),
	}

	if key := required("JWT_SIGNING_KEY"); key != "" {
		if len(key) < minJWTKeyBytes {
			fail("JWT_SIGNING_KEY", "must be at least 32 characters")
		}
		cfg.JWTSigningKey = []byte(key)
	}

	if encoded := required("MASTER_ENCRYPTION_KEY"); encoded != "" {
		key, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || len(key) != masterKeyBytes {
			fail("MASTER_ENCRYPTION_KEY", "must be 32 bytes encoded as base64")
		}
		cfg.MasterEncryptionKey = key
	}

	timezone := getenv("APP_TIMEZONE")
	if timezone == "" {
		timezone = "Asia/Bangkok"
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		fail("APP_TIMEZONE", "is not a known timezone")
	}
	cfg.Location = location

	baseURL := getenv("APP_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}
	if parsed, err := url.Parse(baseURL); err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		fail("APP_BASE_URL", "must be an http or https URL")
	}
	cfg.AppBaseURL = strings.TrimRight(baseURL, "/")

	if host := getenv("SMTP_HOST"); host != "" {
		port, err := strconv.Atoi(getenv("SMTP_PORT"))
		if err != nil || port < 1 || port > 65535 {
			fail("SMTP_PORT", "must be a port number")
		}
		cfg.SMTP = SMTP{
			Host:     host,
			Port:     port,
			Username: getenv("SMTP_USERNAME"),
			Password: getenv("SMTP_PASSWORD"),
			From:     required("SMTP_FROM"),
		}
		if cfg.SMTP.From != "" {
			if _, err := mail.ParseAddress(cfg.SMTP.From); err != nil {
				fail("SMTP_FROM", "must be an email address")
			}
		}
	}

	if flag := getenv("SEED_ADMIN_ENABLED"); flag != "" {
		enabled, err := strconv.ParseBool(flag)
		if err != nil {
			fail("SEED_ADMIN_ENABLED", "must be true or false")
		}
		if enabled {
			cfg.SeedAdmin = SeedAdmin{
				Enabled:  true,
				Email:    required("SEED_ADMIN_EMAIL"),
				Password: required("SEED_ADMIN_PASSWORD"),
			}
		}
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return cfg, nil
}
