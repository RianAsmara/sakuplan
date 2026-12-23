package config

import (
	"slices"
	"testing"
	"time"
)

func TestLoadDefaultsAndOverrides(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/sakuplan?sslmode=disable")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("ACCESS_TOKEN_TTL", "20m")
	t.Setenv("DB_MAX_CONNS", "15")
	t.Setenv("SUMOPOD_API_KEY", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddress != ":8080" || cfg.AccessTTL != 20*time.Minute || cfg.DBMaxConns != 15 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadRejectsWeakJWTSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/sakuplan")
	t.Setenv("JWT_SECRET", "too-short")
	if _, err := Load(); err == nil {
		t.Fatal("expected JWT secret validation error")
	}
}

func TestLoadRejectsInvalidPositiveInteger(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/sakuplan")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("DB_MAX_CONNS", "0")
	if _, err := Load(); err == nil {
		t.Fatal("expected DB_MAX_CONNS validation error")
	}
}

func TestLoadRejectsDeletionGraceShorterThanAccessToken(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/sakuplan")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DeletionGrace != 720*time.Hour {
		t.Fatalf("unexpected default grace: %v", cfg.DeletionGrace)
	}
	t.Setenv("ACCOUNT_DELETION_GRACE", "1m")
	if _, err = Load(); err == nil {
		t.Fatal("expected ACCOUNT_DELETION_GRACE validation error")
	}
}

func TestLoadAISettings(t *testing.T) {
	cases := []struct {
		name, env, key, baseURL string
		ok                      bool
	}{
		{"no key uses templates only", "production", "", "", true},
		{"default provider", "production", "test-key", "", true},
		{"plain http in production", "production", "test-key", "http://ai.example.com/v1", false},
		{"plain http in development", "development", "test-key", "http://localhost:4000/v1", true},
		{"not a URL", "development", "test-key", "ai.example.com", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://localhost/sakuplan")
			t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
			t.Setenv("APP_ENV", tc.env)
			t.Setenv("SUMOPOD_API_KEY", tc.key)
			t.Setenv("AI_BASE_URL", tc.baseURL)
			t.Setenv("AI_MODEL", "")
			cfg, err := Load()
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v, want ok = %v", err, tc.ok)
			}
			if tc.ok && tc.baseURL == "" && (cfg.AIBaseURL != "https://ai.sumopod.com/v1" || cfg.AIModel != "gpt-4o-mini") {
				t.Fatalf("unexpected defaults: %s %s", cfg.AIBaseURL, cfg.AIModel)
			}
		})
	}
}

func TestLoadTrustedProxies(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/sakuplan")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	cases := []struct {
		value string
		want  []string
		valid bool
	}{
		{"", nil, true},
		{" 10.0.0.1 , 172.16.0.0/12,", []string{"10.0.0.1/32", "172.16.0.0/12"}, true},
		{"2001:DB8:0::1", []string{"2001:db8::1/128"}, true},
		{"::ffff:10.0.0.1", []string{"10.0.0.1/32"}, true},
		{"::ffff:10.0.0.0/104", nil, false}, // would never match
		{"proxy.internal", nil, false},
		{"10.0.0.0/33", nil, false},
		{"0.0.0.0/0", nil, false}, // would trust every peer
		{"::/0", nil, false},
	}
	for _, tt := range cases {
		t.Run(tt.value, func(t *testing.T) {
			t.Setenv("TRUSTED_PROXIES", tt.value)
			cfg, err := Load()
			var got []string
			for _, prefix := range cfg.TrustedProxies {
				got = append(got, prefix.String())
			}
			if (err == nil) != tt.valid || !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, %v, want %v", cfg.TrustedProxies, err, tt.want)
			}
			if tt.valid && cfg.ProxyHeader != "X-Forwarded-For" {
				t.Fatalf("unexpected header %q", cfg.ProxyHeader)
			}
		})
	}
}
