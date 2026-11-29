package services

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/YannClodong/selfcloud/selfcloud_backend/config"
	"github.com/YannClodong/selfcloud/selfcloud_backend/database"
)

func TestNewServicesRejectsInvalidCookieKey(t *testing.T) {
	cfg := &config.SelfcloudConfig{CookieKey: []byte("short")}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := NewServices(context.Background(), logger, cfg, &database.Repositories{}); err == nil {
		t.Fatal("expected invalid cookie key to be rejected")
	}
}

func TestNewServicesPropagatesDiscoveryFailure(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer provider.Close()
	redirect, err := url.Parse(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.SelfcloudConfig{
		CookieKey:  make([]byte, 32),
		OidcConfig: &config.OidcConfig{IssuerURL: *redirect, RedirectUrl: *redirect},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := NewServices(context.Background(), logger, cfg, &database.Repositories{}); err == nil {
		t.Fatal("expected OIDC discovery failure")
	}
}

func TestNewServicesInitializesServices(t *testing.T) {
	var issuer string
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]string{
				"issuer":                 issuer,
				"authorization_endpoint": issuer + "/authorize",
				"token_endpoint":         issuer + "/token",
				"jwks_uri":               issuer + "/jwks",
			})
		case "/jwks":
			_, _ = io.WriteString(w, `{"keys":[]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()
	issuer = provider.URL

	redirect, err := url.Parse(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.SelfcloudConfig{
		CookieKey: make([]byte, 32),
		OidcConfig: &config.OidcConfig{
			IssuerURL:    *redirect,
			ClientID:     "test-client",
			ClientSecret: "test-secret",
			Audience:     "selfcloud-api",
			RedirectUrl:  *redirect,
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	services, err := NewServices(ctx, logger, cfg, &database.Repositories{})
	if err != nil {
		t.Fatalf("NewServices returned error: %v", err)
	}
	if services.Config != cfg || services.Repositories == nil || services.AuthenticationService == nil || services.SecureCookie == nil {
		t.Fatalf("NewServices returned incomplete services: %+v", services)
	}
}
