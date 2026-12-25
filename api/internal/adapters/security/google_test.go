package security_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sakuplan/api/internal/adapters/security"
	"github.com/sakuplan/api/internal/domain"
)

const googleClient = "123-web.apps.googleusercontent.com"

type googleKeys struct {
	key      *rsa.PrivateKey
	kid      string
	requests int
	down     bool
}

func (k *googleKeys) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	k.requests++
	if k.down {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600, must-revalidate")
	enc := base64.RawURLEncoding
	_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]string{"kid": k.kid, "kty": "RSA", "alg": "RS256", "n": enc.EncodeToString(k.key.N.Bytes()), "e": enc.EncodeToString(big.NewInt(int64(k.key.E)).Bytes())}}})
}

func googleFixture(t *testing.T) (*security.Google, *googleKeys, time.Time) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := &googleKeys{key: key, kid: "k1"}
	server := httptest.NewServer(keys)
	t.Cleanup(server.Close)
	return security.NewGoogle(security.GoogleConfig{ClientID: googleClient, Secret: strings.Repeat("s", 32), KeysURL: server.URL}), keys, time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
}

func googleToken(t *testing.T, keys *googleKeys, now time.Time, nonce string, change func(jwt.MapClaims)) string {
	t.Helper()
	claims := jwt.MapClaims{"iss": "https://accounts.google.com", "aud": googleClient, "azp": "123-android", "sub": "g-1", "email": "a@gmail.com", "email_verified": true, "name": "Ani", "nonce": nonce, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}
	if change != nil {
		change(claims)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keys.kid
	raw, err := token.SignedString(keys.key)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestGoogleTokenWorksOnce(t *testing.T) {
	google, keys, now := googleFixture(t)
	challenge, err := google.Challenge(now)
	if err != nil || challenge.ClientID != googleClient {
		t.Fatalf("challenge %+v, %v", challenge, err)
	}
	raw := googleToken(t, keys, now, challenge.Nonce, nil)
	for range 2 { // verifying does not spend it
		identity, err := google.Verify(context.Background(), raw, now)
		if err != nil || identity.Subject != "g-1" || identity.Email != "a@gmail.com" || !identity.EmailVerified || identity.Name != "Ani" {
			t.Fatalf("identity %+v, %v", identity, err)
		}
	}
	identity, _ := google.Verify(context.Background(), raw, now)
	if !google.Use(identity, now) || google.Use(identity, now) {
		t.Fatal("a token must be usable exactly once")
	}
	if _, err = google.Verify(context.Background(), raw, now); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("a used token was accepted: %v", err)
	}
	if keys.requests != 1 {
		t.Fatalf("keys fetched %d times", keys.requests)
	}
}

func TestGoogleRefusesOtherTokens(t *testing.T) {
	google, keys, now := googleFixture(t)
	challenge, _ := google.Challenge(now)
	ctx := context.Background()
	refused := func(name, raw string, at time.Time) {
		t.Helper()
		if _, err := google.Verify(ctx, raw, at); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, change := range map[string]func(jwt.MapClaims){
		"other audience": func(c jwt.MapClaims) { c["aud"] = "456.apps.googleusercontent.com" },
		"android client": func(c jwt.MapClaims) { c["aud"] = "123-android" },
		"other issuer":   func(c jwt.MapClaims) { c["iss"] = "https://accounts.google.com.example" },
		"no subject":     func(c jwt.MapClaims) { delete(c, "sub") },
		"expired":        func(c jwt.MapClaims) { c["exp"] = now.Unix() },
		"no expiry":      func(c jwt.MapClaims) { delete(c, "exp") },
		"no nonce":       func(c jwt.MapClaims) { delete(c, "nonce") },
		"nonce not ours": func(c jwt.MapClaims) { c["nonce"] = base64.RawURLEncoding.EncodeToString(make([]byte, 40)) },
		"changed nonce":  func(c jwt.MapClaims) { c["nonce"] = "B" + challenge.Nonce[1:] },
	} {
		refused(name, googleToken(t, keys, now, challenge.Nonce, change), now)
	}
	good := googleToken(t, keys, now, challenge.Nonce, nil)
	refused("nonce too old", good, now.Add(10*time.Minute))
	refused("changed signature", good[:len(good)-6]+"AAAAAA", now)
	refused("not a token", "x", now)
	refused("huge", strings.Repeat("a", 9000), now)

	claims := jwt.MapClaims{"iss": "accounts.google.com", "aud": googleClient, "sub": "g-1", "nonce": challenge.Nonce, "exp": now.Add(time.Hour).Unix()}
	none := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	none.Header["kid"] = "k1"
	raw, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	refused("unsigned", raw, now)
	hmac := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	hmac.Header["kid"] = "k1"
	raw, _ = hmac.SignedString(keys.key.N.Bytes())
	refused("signed with the public key", raw, now)

	stranger, _ := rsa.GenerateKey(rand.Reader, 2048)
	refused("signed by somebody else", googleToken(t, &googleKeys{key: stranger, kid: "k1"}, now, challenge.Nonce, nil), now)
	asked := keys.requests
	for range 5 {
		refused("unknown key", googleToken(t, &googleKeys{key: stranger, kid: "k9"}, now, challenge.Nonce, nil), now)
	}
	if keys.requests > asked+1 {
		t.Errorf("made-up key ids caused %d requests to Google", keys.requests-asked)
	}
}

func TestGoogleKeysRotateAndFail(t *testing.T) {
	google, keys, now := googleFixture(t)
	verify := func(at time.Time) error {
		challenge, _ := google.Challenge(at)
		_, err := google.Verify(context.Background(), googleToken(t, keys, at, challenge.Nonce, nil), at)
		return err
	}
	if err := verify(now); err != nil {
		t.Fatal(err)
	}
	keys.key, _ = rsa.GenerateKey(rand.Reader, 2048)
	keys.kid = "k2"
	if err := verify(now.Add(time.Minute)); err != nil {
		t.Fatalf("new key: %v", err)
	}
	keys.down = true
	if err := verify(now.Add(30 * time.Minute)); err != nil {
		t.Fatalf("cached key: %v", err)
	}
	if err := verify(now.Add(2 * time.Hour)); !errors.Is(err, domain.ErrGoogleUnavailable) {
		t.Fatalf("without keys: %v", err)
	}
	if _, err := security.NewGoogle(security.GoogleConfig{}).Challenge(now); !errors.Is(err, domain.ErrGoogleUnavailable) {
		t.Fatalf("not configured: %v", err)
	}
}
