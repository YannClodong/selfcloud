package config

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/spf13/viper"
)

func TestOIDCLoginCookieKeyRequired(t *testing.T) {
	for _, key := range []string{"", "not-base64", base64.StdEncoding.EncodeToString(make([]byte, 16))} {
		viper.Set("oidc.login_cookie_key", key)
		if _, err := GetOidcConfig(context.Background()); err == nil {
			t.Fatalf("accepted invalid login cookie key %q", key)
		}
	}
	viper.Set("oidc.login_cookie_key", nil)
}
