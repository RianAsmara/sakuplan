package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment     string
	HTTPAddress     string
	DatabaseURL     string
	DBMaxConns      int32
	JWTSecret       string
	JWTIssuer       string
	JWTAudience     string
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	ShutdownTimeout time.Duration
	DeletionGrace   time.Duration
	AIBaseURL       string
	AIAPIKey        string
	AIModel         string
	GoogleClientID  string
	TrustedProxies  []netip.Prefix
	ProxyHeader     string
}

func Load() (Config, error) {
	cfg := Config{
		Environment:    value("APP_ENV", "development"),
		HTTPAddress:    value("HTTP_ADDRESS", ":8080"),
		DatabaseURL:    strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTIssuer:      value("JWT_ISSUER", "sakuplan-api"),
		JWTAudience:    value("JWT_AUDIENCE", "sakuplan-client"),
		AIBaseURL:      value("AI_BASE_URL", "https://ai.sumopod.com/v1"),
		AIAPIKey:       strings.TrimSpace(os.Getenv("SUMOPOD_API_KEY")),
		AIModel:        value("AI_MODEL", "gpt-4o-mini"),
		GoogleClientID: strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_WEB_ID")),
		ProxyHeader:    value("PROXY_HEADER", "X-Forwarded-For"),
	}
	var err error
	if cfg.DBMaxConns, err = int32Value("DB_MAX_CONNS", 10); err != nil {
		return Config{}, err
	}
	if cfg.AccessTTL, err = duration("ACCESS_TOKEN_TTL", 15*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.RefreshTTL, err = duration("REFRESH_TOKEN_TTL", 30*24*time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = duration("SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.DeletionGrace, err = duration("ACCOUNT_DELETION_GRACE", 30*24*time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.TrustedProxies, err = proxyList("TRUSTED_PROXIES"); err != nil {
		return Config{}, err
	}
	// An access token issued before the request could otherwise still write data
	// after the purge, and nothing would remove it.
	if cfg.DeletionGrace < cfg.AccessTTL {
		return Config{}, errors.New("ACCOUNT_DELETION_GRACE must not be shorter than ACCESS_TOKEN_TTL")
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must contain at least 32 characters")
	}
	if cfg.GoogleClientID != "" && !strings.HasSuffix(cfg.GoogleClientID, ".apps.googleusercontent.com") {
		return Config{}, errors.New("GOOGLE_CLIENT_WEB_ID must be a Google OAuth client id")
	}
	if cfg.AIAPIKey != "" && !validAIBaseURL(cfg.AIBaseURL, cfg.Environment) {
		return Config{}, errors.New("AI_BASE_URL must be an https URL (http is allowed in development)")
	}
	return cfg, nil
}

// validAIBaseURL keeps the API key and budget figures off plaintext links.
func validAIBaseURL(raw, environment string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "https" || (u.Scheme == "http" && environment == "development")
}

// proxyList reads comma-separated addresses and CIDR ranges. A mistake fails the
// start, because it would otherwise silently change whose address is believed.
func proxyList(key string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for item := range strings.SplitSeq(os.Getenv(key), ",") {
		if item = strings.TrimSpace(item); item == "" {
			continue
		}
		if addr, err := netip.ParseAddr(item); err == nil {
			addr = addr.Unmap()
			out = append(out, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil || prefix.Bits() == 0 || prefix.Addr().Is4In6() {
			return nil, fmt.Errorf("%s: %q is not an address or a limited CIDR range", key, item)
		}
		out = append(out, prefix.Masked())
	}
	return out, nil
}

func value(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
func duration(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return d, nil
}
func int32Value(key string, fallback int32) (int32, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	return int32(n), nil
}
