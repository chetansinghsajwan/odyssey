package server_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/oauth"
	"github.com/chetansinghsajwan/odyssey/backend/internal/server"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
)

const challenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"

func newSocialServer(t *testing.T) http.Handler {
	t.Helper()

	return server.New(server.Dependencies{
		Accounts: accounts.New(testdb.Open(t)),
		Social: server.SocialSignIn{
			Client:        oauth.NewClient(nil),
			Providers:     map[string]oauth.Provider{"google": oauth.Google("client-id", "secret")},
			PublicBaseURL: "https://api.example.com",
			RedirectURIs:  []string{"http://localhost:5173/auth/done"},
		},
	})
}

func TestStartSocialSignInRedirectsToTheProvider(t *testing.T) {
	handler := newSocialServer(t)
	query := url.Values{"redirectUri": {"http://localhost:5173/auth/done"}, "codeChallenge": {challenge}}

	response := send(t, handler, http.MethodGet, "/auth/google/start?"+query.Encode(), "", "")
	if response.Code != http.StatusFound {
		t.Fatalf("status = %d: %s", response.Code, response.Body)
	}

	location, err := url.Parse(response.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}

	got := location.Query()
	if location.Host != "accounts.google.com" || got.Get("client_id") != "client-id" ||
		got.Get("redirect_uri") != "https://api.example.com/auth/google/callback" ||
		got.Get("code_challenge_method") != "S256" || got.Get("state") == "" || got.Get("nonce") == "" {
		t.Fatalf("location = %s", location)
	}
}

func TestStartSocialSignInRefusesBadRequests(t *testing.T) {
	handler := newSocialServer(t)
	good := "redirectUri=" + url.QueryEscape("http://localhost:5173/auth/done") + "&codeChallenge=" + challenge

	cases := map[string]struct {
		path   string
		status int
	}{
		"unknown provider":  {"/auth/myspace/start?" + good, http.StatusNotFound},
		"foreign redirect":  {"/auth/google/start?redirectUri=https://evil.example&codeChallenge=" + challenge, http.StatusBadRequest},
		"short challenge":   {"/auth/google/start?redirectUri=http://localhost:5173/auth/done&codeChallenge=abc", http.StatusBadRequest},
		"unknown time zone": {"/auth/google/start?" + good + "&timeZone=Mars/Base", http.StatusBadRequest},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			response := send(t, handler, http.MethodGet, test.path, "", "")
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.status, response.Body)
			}
		})
	}
}

func TestSocialCallbackRefusesAnUnknownState(t *testing.T) {
	handler := newSocialServer(t)

	response := send(t, handler, http.MethodGet, "/auth/google/callback?code=x&state="+uuid.NewString(), "", "")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", response.Code, response.Body)
	}
}

func TestSocialCallbackReturnsTheProviderError(t *testing.T) {
	handler := newSocialServer(t)
	query := url.Values{"redirectUri": {"http://localhost:5173/auth/done"}, "codeChallenge": {challenge}}

	start := send(t, handler, http.MethodGet, "/auth/google/start?"+query.Encode(), "", "")

	location, err := url.Parse(start.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}

	state := location.Query().Get("state")

	response := send(t, handler, http.MethodGet, "/auth/google/callback?error=access_denied&state="+state, "", "")
	if response.Code != http.StatusFound ||
		!strings.Contains(response.Header().Get("Location"), "error=access_denied") {
		t.Fatalf("status = %d, location = %q", response.Code, response.Header().Get("Location"))
	}

	again := send(t, handler, http.MethodGet, "/auth/google/callback?error=access_denied&state="+state, "", "")
	if again.Code != http.StatusBadRequest {
		t.Fatalf("a reused state got %d, want 400", again.Code)
	}
}

func TestExchangeRefusesAnUnknownCode(t *testing.T) {
	handler := newSocialServer(t)
	body := `{"code":"nope","codeVerifier":"` + strings.Repeat("a", 43) + `"}`

	response := send(t, handler, http.MethodPost, "/auth/exchange", body, "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d: %s", response.Code, response.Body)
	}
}
