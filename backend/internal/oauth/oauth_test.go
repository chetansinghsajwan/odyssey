package oauth_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/oauth"
)

// fakeProvider is an OpenID Connect provider that signs the ID token set in claims.
type fakeProvider struct {
	server   *httptest.Server
	key      *rsa.PrivateKey
	signer   *rsa.PrivateKey
	claims   map[string]any
	provider oauth.Provider
	form     url.Values
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	fake := &fakeProvider{key: key, signer: key}

	mux := http.NewServeMux()
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "k1",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		fake.form = r.PostForm

		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": fake.sign(fake.claims)})
	})

	fake.server = httptest.NewServer(mux)
	t.Cleanup(fake.server.Close)

	fake.provider = oauth.Provider{
		ID: "google", ClientID: "client", ClientSecret: "secret",
		TokenURL: fake.server.URL + "/token", JWKSURL: fake.server.URL + "/keys",
		Issuers: []string{"https://accounts.google.com"},
	}
	fake.claims = map[string]any{
		"iss": "https://accounts.google.com", "aud": "client", "sub": "42", "nonce": "n1",
		"exp": time.Now().Add(time.Hour).Unix(), "email": "a@example.com", "email_verified": true, "name": "Ada",
	}

	return fake
}

func (f *fakeProvider) sign(claims map[string]any) string {
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1"})
	payload, _ := json.Marshal(claims)

	signing := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(signing))
	signature, _ := rsa.SignPKCS1v15(rand.Reader, f.signer, crypto.SHA256, digest[:])

	return signing + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func TestExchangeReturnsTheIdentity(t *testing.T) {
	fake := newFakeProvider(t)

	identity, err := oauth.NewClient(nil).Exchange(t.Context(), fake.provider, "code", "verifier", "http://cb", "n1")
	if err != nil {
		t.Fatal(err)
	}

	if identity != (oauth.Identity{Subject: "42", Email: "a@example.com", EmailVerified: true, Name: "Ada"}) {
		t.Fatalf("identity = %+v", identity)
	}

	if fake.form.Get("code_verifier") != "verifier" || fake.form.Get("client_secret") != "secret" {
		t.Fatalf("token request = %v", fake.form)
	}
}

func TestExchangeRejectsBadTokens(t *testing.T) {
	cases := map[string]func(claims map[string]any){
		"wrong issuer":   func(c map[string]any) { c["iss"] = "https://evil.example" },
		"wrong audience": func(c map[string]any) { c["aud"] = "other" },
		"expired":        func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() },
		"wrong nonce":    func(c map[string]any) { c["nonce"] = "other" },
		"no subject":     func(c map[string]any) { c["sub"] = "" },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			fake := newFakeProvider(t)
			change(fake.claims)

			_, err := oauth.NewClient(nil).Exchange(t.Context(), fake.provider, "code", "v", "http://cb", "n1")
			if !errors.Is(err, oauth.ErrInvalidToken) {
				t.Fatalf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestExchangeRejectsAForgedSignature(t *testing.T) {
	fake := newFakeProvider(t)

	forger, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	// The key set still lists the original key, so a token signed by another key must fail.
	fake.signer = forger

	_, err = oauth.NewClient(nil).Exchange(t.Context(), fake.provider, "code", "v", "http://cb", "n1")
	if !errors.Is(err, oauth.ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestAuthorizeURLAsksForPKCE(t *testing.T) {
	address := oauth.Google("id", "secret").AuthorizeURL("http://cb", "s", "n", "c")

	for _, want := range []string{"code_challenge=c", "code_challenge_method=S256", "state=s", "nonce=n", "client_id=id"} {
		if !strings.Contains(address, want) {
			t.Errorf("%q is missing %q", address, want)
		}
	}
}
