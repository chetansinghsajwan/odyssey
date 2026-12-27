package oauth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// keyTTL is how long a provider's signing keys are kept before they are fetched again. keyRetry is
// the shortest time between two fetches, so a token with an unknown key ID cannot make the
// server hammer the provider.
const (
	keyTTL   = time.Hour
	keyRetry = time.Minute
)

// keyCache holds the signing keys of each provider's JWKS URL.
type keyCache struct {
	http *http.Client
	mu   sync.Mutex
	sets map[string]*keySet
}

// keySet is the keys fetched from one JWKS URL.
type keySet struct {
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time
}

func newKeyCache(httpClient *http.Client) *keyCache {
	return &keyCache{http: httpClient, sets: map[string]*keySet{}}
}

// key returns the RSA key with the ID kid. It fetches the set when it is missing, older than
// keyTTL, or lacks the kid and was fetched more than keyRetry ago.
func (c *keyCache) key(ctx context.Context, jwksURL, kid string, now time.Time) (*rsa.PublicKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	set := c.sets[jwksURL]
	if set != nil && now.Sub(set.fetchedAt) < keyTTL {
		key, ok := set.keys[kid]
		if ok {
			return key, nil
		}

		if now.Sub(set.fetchedAt) < keyRetry {
			return nil, fmt.Errorf("%w: unknown key %q", ErrInvalidToken, kid)
		}
	}

	keys, err := c.fetch(ctx, jwksURL)
	if err != nil {
		return nil, err
	}

	c.sets[jwksURL] = &keySet{keys: keys, fetchedAt: now}

	key, ok := keys[kid]
	if !ok {
		return nil, fmt.Errorf("%w: unknown key %q", ErrInvalidToken, kid)
	}

	return key, nil
}

// fetch downloads a JWKS and returns its RSA keys by ID.
func (c *keyCache) fetch(ctx context.Context, jwksURL string) (map[string]*rsa.PublicKey, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build the key request: %w", err)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch the signing keys: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch the signing keys: the server answered %d", response.StatusCode)
	}

	var document struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}

	err = json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(&document)
	if err != nil {
		return nil, fmt.Errorf("read the signing keys: %w", err)
	}

	keys := map[string]*rsa.PublicKey{}

	for _, entry := range document.Keys {
		if entry.Kty != "RSA" {
			continue
		}

		modulus, errN := base64.RawURLEncoding.DecodeString(entry.N)
		exponent, errE := base64.RawURLEncoding.DecodeString(entry.E)

		if errN != nil || errE != nil {
			continue
		}

		keys[entry.Kid] = &rsa.PublicKey{
			N: new(big.Int).SetBytes(modulus),
			E: int(new(big.Int).SetBytes(exponent).Int64()),
		}
	}

	return keys, nil
}

// boolOrString reads a JSON true or "true". Some providers send the second form.
type boolOrString bool

func (b *boolOrString) UnmarshalJSON(data []byte) error {
	*b = string(data) == "true" || string(data) == `"true"`

	return nil
}

// audience reads the aud claim, which is a string or a list of strings.
type audience []string

func (a *audience) UnmarshalJSON(data []byte) error {
	var one string

	if json.Unmarshal(data, &one) == nil {
		*a = audience{one}

		return nil
	}

	return json.Unmarshal(data, (*[]string)(a))
}

// verify checks an ID token's signature, issuer, audience, expiry and nonce, and returns the
// identity it carries. Only RS256 is accepted, so a token cannot choose a weaker algorithm.
func (c *Client) verify(ctx context.Context, p Provider, token, nonce string) (Identity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Identity{}, fmt.Errorf("%w: it is not a JWT", ErrInvalidToken)
	}

	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}

	err := decodePart(parts[0], &header)
	if err != nil || header.Alg != "RS256" {
		return Identity{}, fmt.Errorf("%w: the algorithm is not RS256", ErrInvalidToken)
	}

	now := c.now()

	key, err := c.keys.key(ctx, p.JWKSURL, header.Kid, now)
	if err != nil {
		return Identity{}, err
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Identity{}, fmt.Errorf("%w: the signature is not base64", ErrInvalidToken)
	}

	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))

	err = rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: the signature does not match", ErrInvalidToken)
	}

	var claims struct {
		Issuer        string       `json:"iss"`
		Subject       string       `json:"sub"`
		Audience      audience     `json:"aud"`
		ExpiresAt     int64        `json:"exp"`
		Nonce         string       `json:"nonce"`
		Email         string       `json:"email"`
		EmailVerified boolOrString `json:"email_verified"`
		Name          string       `json:"name"`
	}

	err = decodePart(parts[1], &claims)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: the claims are not JSON", ErrInvalidToken)
	}

	switch {
	case !slices.Contains(p.Issuers, claims.Issuer):
		return Identity{}, fmt.Errorf("%w: issuer %q", ErrInvalidToken, claims.Issuer)
	case !slices.Contains(claims.Audience, p.ClientID):
		return Identity{}, fmt.Errorf("%w: it is for another client", ErrInvalidToken)
	case now.Unix() >= claims.ExpiresAt:
		return Identity{}, fmt.Errorf("%w: it is expired", ErrInvalidToken)
	case claims.Nonce == "" || claims.Nonce != nonce:
		return Identity{}, fmt.Errorf("%w: the nonce does not match", ErrInvalidToken)
	case claims.Subject == "":
		return Identity{}, fmt.Errorf("%w: it has no subject", ErrInvalidToken)
	}

	return Identity{
		Subject:       claims.Subject,
		Email:         claims.Email,
		EmailVerified: bool(claims.EmailVerified),
		Name:          claims.Name,
	}, nil
}

// decodePart decodes one base64url JSON part of a JWT into out.
func decodePart(part string, out any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return fmt.Errorf("decode a token part: %w", err)
	}

	return json.Unmarshal(raw, out)
}
