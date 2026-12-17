package config

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
	"github.com/spf13/viper"
)

type SelfcloudConfig struct {
	OidcConfig *OidcConfig
	CookieKey  []byte

	PostgresDSN string
	ListenHost  string
	Port        int

	FrontendStaticPath string
	CorsAllowedOrigins []string

	Debug bool

	Scopes *ScopesConfig
}

func GetConfig(context context.Context) (*SelfcloudConfig, error) {
	viper.SetEnvPrefix("selfcloud")
	viper.AutomaticEnv()
	viper.SetDefault("listen_host", "127.0.0.1")
	viper.SetDefault("cors_allowed_origins", []string{"http://localhost:5173"})

	key, err := base64.StdEncoding.DecodeString(viper.GetString("cookie_key"))
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("cookie_key must be a base64-encoded 32-byte key")
	}

	oidcConfig, err := GetOidcConfig(context)
	if err != nil {
		return nil, err
	}

	return &SelfcloudConfig{
		PostgresDSN:        viper.GetString("postgresql_dsn"),
		CookieKey:          key,
		ListenHost:         viper.GetString("listen_host"),
		Port:               viper.GetInt("port"),
		OidcConfig:         oidcConfig,
		Scopes:             NewScopesConfig(),
		Debug:              viper.GetBool("debug"),
		FrontendStaticPath: utils.CoalesceString("frontend", utils.Ptr(viper.GetString("frontend"))),
		CorsAllowedOrigins: viper.GetStringSlice("cors_allowed_origins"),
	}, nil
}
