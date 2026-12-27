// Package oauth signs a user in with an OpenID Connect provider, such as Google, using the
// authorization code flow with PKCE. It has no database code: it builds the provider's sign-in
// URL, trades the returned code for an ID token and checks that token.
package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrInvalidToken means the provider's answer cannot be trusted: its ID token is malformed, signed
// by an unknown key, issued to another client, expired or for another sign-in.
var ErrInvalidToken = errors.New("the identity token is not valid")

// maxResponseBytes is the most bytes read from a provider's answer, so a faulty provider cannot
// fill the server's memory.
const maxResponseBytes = 1 << 20

// Provider describes one OpenID Connect provider and this server's client at it.
type Provider struct {
	// ID is the provider's name in the API and in the sign_in_provider enum, such as "google".
	ID string

	// ClientID and ClientSecret identify this server at the provider.
	ClientID     string
	ClientSecret string

	// AuthURL is where the browser is sent to sign in, and TokenURL is where the code is traded.
	AuthURL  string
	TokenURL string

	// JWKSURL lists the keys that sign the provider's ID tokens.
	JWKSURL string

	// Issuers are the values the ID token's iss claim may have.
	Issuers []string

	// Scopes are the space-separated scopes asked for.
	Scopes string
}

// Google returns the provider for Google sign-in.
func Google(clientID, clientSecret string) Provider {
	return Provider{
		ID:           "google",
		ClientID:     clientID,
		ClientSecret: clientSecret,
		AuthURL:      "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL:     "https://oauth2.googleapis.com/token",
		JWKSURL:      "https://www.googleapis.com/oauth2/v3/certs",
		Issuers:      []string{"https://accounts.google.com", "accounts.google.com"},
		Scopes:       "openid email profile",
	}
}

// Identity is who the provider says the user is.
type Identity struct {
	// Subject is the provider's stable ID of the user.
	Subject string

	// Email is the user's email at the provider.
	Email string

	// EmailVerified is true when the provider checked that the user owns Email.
	EmailVerified bool

	// Name is the user's full name, or empty when the provider did not send one.
	Name string
}

// AuthorizeURL returns the provider URL to send the browser to. The provider sends it back to
// redirectURI with the state and a code.
func (p Provider) AuthorizeURL(redirectURI, state, nonce, challenge string) string {
	query := url.Values{
		"response_type":         {"code"},
		"client_id":             {p.ClientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {p.Scopes},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"prompt":                {"select_account"},
	}

	return p.AuthURL + "?" + query.Encode()
}

// Client calls providers. It keeps their signing keys between calls.
type Client struct {
	http *http.Client
	keys *keyCache
	now  func() time.Time
}

// NewClient returns a Client that calls providers with the HTTP client, which tests replace.
// A nil HTTP client means one with a 10 second timeout.
func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	return &Client{http: httpClient, keys: newKeyCache(httpClient), now: time.Now}
}

// Exchange trades an authorization code for an ID token and returns the user it names. It fails
// with ErrInvalidToken when the token is not for this client, this sign-in (the nonce) and an
// unexpired time.
func (c *Client) Exchange(ctx context.Context, p Provider, code, verifier, redirectURI, nonce string) (Identity, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"code_verifier": {verifier},
		"redirect_uri":  {redirectURI},
		"client_id":     {p.ClientID},
		"client_secret": {p.ClientSecret},
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Identity{}, fmt.Errorf("build the token request: %w", err)
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")

	response, err := c.http.Do(request)
	if err != nil {
		return Identity{}, fmt.Errorf("call the %s token endpoint: %w", p.ID, err)
	}
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return Identity{}, fmt.Errorf("read the %s token response: %w", p.ID, err)
	}

	if response.StatusCode != http.StatusOK {
		// The body is not logged: it can echo the code.
		return Identity{}, fmt.Errorf("the %s token endpoint answered %d", p.ID, response.StatusCode)
	}

	var tokens struct {
		IDToken string `json:"id_token"`
	}

	err = json.Unmarshal(body, &tokens)
	if err != nil || tokens.IDToken == "" {
		return Identity{}, fmt.Errorf("%w: the %s token response has no id_token", ErrInvalidToken, p.ID)
	}

	return c.verify(ctx, p, tokens.IDToken, nonce)
}
