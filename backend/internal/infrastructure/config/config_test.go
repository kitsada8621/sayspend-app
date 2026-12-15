package config

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

// validEnv returns a complete environment built from throwaway values.
func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":          "postgres://db/app",
		"JWT_SIGNING_KEY":       strings.Repeat("k", 32),
		"MASTER_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(make([]byte, 32)),
	}
}

func load(env map[string]string) (Config, error) {
	return Load(func(name string) string { return env[name] })
}

func TestLoadAppliesDefaults(t *testing.T) {
	cfg, err := load(validEnv())
	if err != nil {
		t.Fatal(err)
	}

	if got := cfg.Location.String(); got != "Asia/Bangkok" {
		t.Errorf("Location = %s, want Asia/Bangkok", got)
	}
	if cfg.InvitationLinkTTL != 7*24*time.Hour {
		t.Errorf("InvitationLinkTTL = %s, want 168h", cfg.InvitationLinkTTL)
	}
	if cfg.PasswordResetLinkTTL != 24*time.Hour {
		t.Errorf("PasswordResetLinkTTL = %s, want 24h", cfg.PasswordResetLinkTTL)
	}
}

func TestLoadTrimsTheBaseURL(t *testing.T) {
	env := validEnv()
	env["APP_BASE_URL"] = "https://sayspend.example/"

	cfg, err := load(env)

	if err != nil || cfg.AppBaseURL != "https://sayspend.example" {
		t.Errorf("AppBaseURL = %q, err = %v", cfg.AppBaseURL, err)
	}
}

func TestLoadRejectsInvalidEnv(t *testing.T) {
	tests := []struct {
		name string
		set  map[string]string
		want string
	}{
		{"no database", map[string]string{"DATABASE_URL": ""}, "DATABASE_URL"},
		{"short JWT key", map[string]string{"JWT_SIGNING_KEY": "too-short-value"}, "JWT_SIGNING_KEY"},
		{"placeholder master key", map[string]string{"MASTER_ENCRYPTION_KEY": "change-me"}, "MASTER_ENCRYPTION_KEY"},
		{"unknown timezone", map[string]string{"APP_TIMEZONE": "Mars/Base"}, "APP_TIMEZONE"},
		{"bad lifetime", map[string]string{"INVITATION_LINK_TTL": "7d"}, "INVITATION_LINK_TTL"},
		{"negative lifetime", map[string]string{"PASSWORD_RESET_LINK_TTL": "-1h"}, "PASSWORD_RESET_LINK_TTL"},
		{"SMTP host without sender", map[string]string{"SMTP_HOST": "mail", "SMTP_PORT": "587"}, "SMTP_FROM"},
		{"base URL without scheme", map[string]string{"APP_BASE_URL": "sayspend.example"}, "APP_BASE_URL"},
		{"base URL with a query", map[string]string{"APP_BASE_URL": "https://sayspend.example/?a=1"}, "APP_BASE_URL"},
		{"SMTP sender not an address", map[string]string{"SMTP_HOST": "mail", "SMTP_PORT": "587", "SMTP_FROM": "nobody"}, "SMTP_FROM"},
		{"seeder without password", map[string]string{"SEED_ADMIN_ENABLED": "true", "SEED_ADMIN_EMAIL": "a@example.com"}, "SEED_ADMIN_PASSWORD"},
		{"seeder flag not a boolean", map[string]string{"SEED_ADMIN_ENABLED": "yes please"}, "SEED_ADMIN_ENABLED"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := validEnv()
			for name, value := range tt.set {
				env[name] = value
			}

			_, err := load(env)

			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to name %s", err, tt.want)
			}
			// The offending value may be a secret, so it must not be echoed.
			if value := tt.set[tt.want]; value != "" && strings.Contains(err.Error(), value) {
				t.Errorf("error %q echoes the value of %s", err, tt.want)
			}
		})
	}
}
