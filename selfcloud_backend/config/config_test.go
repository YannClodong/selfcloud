package config

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spf13/viper"
)

func TestListenHostConfiguration(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	t.Setenv("SELFCLOUD_LISTEN_HOST", "")
	t.Setenv("SELFCLOUD_COOKIE_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))

	var issuer string
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"issuer":%q,"authorization_endpoint":"%s/auth","token_endpoint":"%s/token","jwks_uri":"%s/keys"}`, issuer, issuer, issuer, issuer)
	}))
	defer provider.Close()
	issuer = provider.URL
	viper.Set("oidc.issuer_url", issuer)
	viper.Set("oidc.redirect_url", issuer+"/callback")
	viper.Set("oidc.client_id", "test-client")
	viper.Set("oidc.client_secret", "test-secret")
	viper.Set("oidc.audience", "selfcloud-api")

	cfg, err := GetConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenHost != "127.0.0.1" {
		t.Fatalf("default listen host = %q, want 127.0.0.1", cfg.ListenHost)
	}
	if len(cfg.CorsAllowedOrigins) != 1 || cfg.CorsAllowedOrigins[0] != "http://localhost:5173" {
		t.Fatalf("default CORS origins = %v", cfg.CorsAllowedOrigins)
	}

	t.Setenv("SELFCLOUD_LISTEN_HOST", "0.0.0.0")
	viper.Set("cors_allowed_origins", []string{"http://localhost:5173", "http://localhost:5174"})
	cfg, err = GetConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenHost != "0.0.0.0" {
		t.Fatalf("configured listen host = %q, want 0.0.0.0", cfg.ListenHost)
	}
	if len(cfg.CorsAllowedOrigins) != 2 || cfg.CorsAllowedOrigins[1] != "http://localhost:5174" {
		t.Fatalf("configured CORS origins = %v", cfg.CorsAllowedOrigins)
	}
}
