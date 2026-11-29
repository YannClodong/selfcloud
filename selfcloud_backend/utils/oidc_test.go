package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestOidcClientUsesAuthorizationRedirectURIForTokenExchange(t *testing.T) {
	var tokenRedirectURI string
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse token request form: %v", err)
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		tokenRedirectURI = r.Form.Get("redirect_uri")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(OidcTokenResponse{
			AccessToken: "access-token",
			TokenType:   "Bearer",
		})
	}))
	defer tokenServer.Close()

	redirectURL, err := url.Parse("https://app.example/callback")
	if err != nil {
		t.Fatal(err)
	}
	client := &OidcClient{
		config: &OidcClientConfig{
			ClientID:     "test-client",
			ClientSecret: "test-secret",
			RedirectUrl:  *redirectURL,
		},
		_wellKnown: &OidcWellKwnown{
			AuthorizationEndpoint: "https://issuer.example/authorize",
			TokenEndpoint:         tokenServer.URL + "/token",
		},
		_wellKnownExpireAt: time.Now().Add(time.Hour),
		_wellKnowning:      &sync.Mutex{},
	}

	login, err := client.GenerateLoginUrl("https://app.example/projects", []string{"openid"})
	if err != nil {
		t.Fatalf("generate login URL: %v", err)
	}
	authorizationURL, err := url.Parse(login.Url)
	if err != nil {
		t.Fatalf("parse authorization URL: %v", err)
	}
	expectedRedirectURI := authorizationURL.Query().Get("redirect_uri")
	if !strings.Contains(expectedRedirectURI, "return_to=") {
		t.Fatalf("authorization redirect URI = %q, want return_to query", expectedRedirectURI)
	}

	if _, err := client.HandleCallback("authorization-code", login.Session.State, login.Session); err != nil {
		t.Fatalf("exchange authorization code: %v", err)
	}
	if tokenRedirectURI != expectedRedirectURI {
		t.Fatalf("token redirect URI = %q, want %q", tokenRedirectURI, expectedRedirectURI)
	}
}
