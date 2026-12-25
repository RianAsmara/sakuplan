package security

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sakuplan/api/internal/domain"
	"github.com/sakuplan/api/internal/ports"
)

const (
	googleKeysURL = "https://www.googleapis.com/oauth2/v3/certs"
	// Long enough to choose an account and then type the SakuPlan password.
	googleNonceTTL    = 10 * time.Minute
	googleKeysTimeout = 5 * time.Second
	// googleKeysPause limits how often made-up key ids make us ask Google.
	googleKeysPause    = 10 * time.Second
	maxGoogleToken     = 8 << 10
	googleNoncePayload = 24
	googleNonceMAC     = 16
)

type GoogleConfig struct {
	// ClientID is the OAuth client of type "Web application". Empty turns the sign-in off.
	ClientID string
	// Secret signs the nonces.
	Secret  string
	KeysURL string
	HTTP    *http.Client
}

// Google checks ID tokens as described at
// https://developers.google.com/identity/gsi/web/guides/verify-google-id-token.
// Used nonces live in this process only, like the attempt limits: with several
// instances a token could be used once on each.
type Google struct {
	cfg      GoogleConfig
	nonceKey []byte

	keysMu      sync.Mutex
	keys        map[string]*rsa.PublicKey
	keysExpire  time.Time
	keysAskedAt time.Time

	usedMu sync.Mutex
	used   map[string]time.Time
}

func NewGoogle(cfg GoogleConfig) *Google {
	if cfg.KeysURL == "" {
		cfg.KeysURL = googleKeysURL
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: googleKeysTimeout}
	}
	mac := hmac.New(sha256.New, []byte(cfg.Secret))
	mac.Write([]byte("google-sign-in-nonce"))
	return &Google{cfg: cfg, nonceKey: mac.Sum(nil), used: map[string]time.Time{}}
}

// Challenge issues a nonce that carries its own expiry and signature, so nothing
// is stored for a sign-in that is never finished.
func (g *Google) Challenge(now time.Time) (ports.GoogleChallenge, error) {
	if g.cfg.ClientID == "" {
		return ports.GoogleChallenge{}, domain.ErrGoogleUnavailable
	}
	payload := make([]byte, googleNoncePayload)
	binary.BigEndian.PutUint64(payload, uint64(now.Add(googleNonceTTL).Unix())) // #nosec G115 -- a time after 1970
	if _, err := rand.Read(payload[8:]); err != nil {
		return ports.GoogleChallenge{}, fmt.Errorf("generate nonce: %w", err)
	}
	return ports.GoogleChallenge{ClientID: g.cfg.ClientID, Nonce: base64.RawURLEncoding.EncodeToString(append(payload, g.sign(payload)...))}, nil
}

func (g *Google) sign(payload []byte) []byte {
	mac := hmac.New(sha256.New, g.nonceKey)
	mac.Write(payload)
	return mac.Sum(nil)[:googleNonceMAC]
}

// nonceExpiry reports when a nonce of ours expires.
func (g *Google) nonceExpiry(nonce string) (time.Time, bool) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(nonce)
	if err != nil || len(raw) != googleNoncePayload+googleNonceMAC || !hmac.Equal(raw[googleNoncePayload:], g.sign(raw[:googleNoncePayload])) {
		return time.Time{}, false
	}
	return time.Unix(int64(binary.BigEndian.Uint64(raw)), 0), true // #nosec G115 -- we signed it
}

type googleClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Nonce         string `json:"nonce"`
	jwt.RegisteredClaims
}

// Verify returns ErrInvalidCredentials for a token that is not good, and
// ErrGoogleUnavailable when that could not be found out.
func (g *Google) Verify(ctx context.Context, raw string, now time.Time) (ports.GoogleIdentity, error) {
	if g.cfg.ClientID == "" {
		return ports.GoogleIdentity{}, domain.ErrGoogleUnavailable
	}
	if raw == "" || len(raw) > maxGoogleToken {
		return ports.GoogleIdentity{}, domain.ErrInvalidCredentials
	}
	claims := &googleClaims{}
	_, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		return g.key(ctx, kid, now)
	}, jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}), jwt.WithAudience(g.cfg.ClientID), jwt.WithExpirationRequired(), jwt.WithTimeFunc(func() time.Time { return now }))
	if errors.Is(err, domain.ErrGoogleUnavailable) {
		return ports.GoogleIdentity{}, err
	}
	if err != nil || claims.Subject == "" || (claims.Issuer != "accounts.google.com" && claims.Issuer != "https://accounts.google.com") {
		return ports.GoogleIdentity{}, domain.ErrInvalidCredentials
	}
	if expiry, ok := g.nonceExpiry(claims.Nonce); !ok || !expiry.After(now) || g.isUsed(claims.Nonce) {
		return ports.GoogleIdentity{}, domain.ErrInvalidCredentials
	}
	return ports.GoogleIdentity{Subject: claims.Subject, Email: claims.Email, EmailVerified: claims.EmailVerified, Name: claims.Name, Nonce: claims.Nonce}, nil
}

func (g *Google) isUsed(nonce string) bool {
	g.usedMu.Lock()
	defer g.usedMu.Unlock()
	_, used := g.used[nonce]
	return used
}

func (g *Google) Use(identity ports.GoogleIdentity, now time.Time) bool {
	expiry, ok := g.nonceExpiry(identity.Nonce)
	if !ok || !expiry.After(now) {
		return false
	}
	g.usedMu.Lock()
	defer g.usedMu.Unlock()
	for nonce, end := range g.used {
		if !end.After(now) {
			delete(g.used, nonce)
		}
	}
	if _, used := g.used[identity.Nonce]; used {
		return false
	}
	g.used[strings.Clone(identity.Nonce)] = expiry
	return true
}

func (g *Google) key(ctx context.Context, kid string, now time.Time) (*rsa.PublicKey, error) {
	g.keysMu.Lock()
	defer g.keysMu.Unlock()
	fresh := now.Before(g.keysExpire)
	if key := g.keys[kid]; key != nil && fresh {
		return key, nil
	}
	if now.Sub(g.keysAskedAt) >= googleKeysPause {
		g.keysAskedAt = now
		keys, ttl, err := g.fetchKeys(ctx)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", domain.ErrGoogleUnavailable, err)
		}
		g.keys, g.keysExpire, fresh = keys, now.Add(ttl), true
	}
	if !fresh {
		return nil, domain.ErrGoogleUnavailable
	}
	if key := g.keys[kid]; key != nil {
		return key, nil
	}
	return nil, errors.New("unknown key id")
}

func (g *Google) fetchKeys(ctx context.Context) (map[string]*rsa.PublicKey, time.Duration, error) {
	// Everybody needs the keys, also when the one who asked has left.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), googleKeysTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.cfg.KeysURL, nil)
	if err != nil {
		return nil, 0, err
	}
	res, err := g.cfg.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("google keys: status %d", res.StatusCode)
	}
	var body struct {
		Keys []struct{ Kid, Kty, N, E string }
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body); err != nil {
		return nil, 0, fmt.Errorf("google keys: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range body.Keys {
		n, nErr := base64.RawURLEncoding.DecodeString(k.N)
		e, eErr := base64.RawURLEncoding.DecodeString(k.E)
		if k.Kty != "RSA" || k.Kid == "" || nErr != nil || eErr != nil || len(n) < 256 || len(e) == 0 || len(e) > 4 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	if len(keys) == 0 {
		return nil, 0, errors.New("google keys: none usable")
	}
	return keys, keysTTL(res.Header.Get("Cache-Control")), nil
}

// keysTTL follows Google's max-age, between five minutes and a day.
func keysTTL(cacheControl string) time.Duration {
	ttl := time.Duration(0)
	for part := range strings.SplitSeq(cacheControl, ",") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(part), "max-age="); ok {
			if seconds, err := strconv.Atoi(value); err == nil && seconds < 1<<30 {
				ttl = time.Duration(seconds) * time.Second
			}
		}
	}
	return min(max(ttl, 5*time.Minute), 24*time.Hour)
}
