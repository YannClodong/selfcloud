package config

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/spf13/viper"
)

type OidcConfig struct {
	IssuerURL    url.URL
	ClientID     string
	ClientSecret string
	Audience     string
	RedirectUrl  url.URL
	Scopes       []string
}

func GetOidcConfig(context context.Context) (*OidcConfig, error) {
	viper.BindEnv("oidc.client_secret", "SELFCLOUD_OIDC_CLIENT_SECRET")
	var err error
	rawRedirectUrl := viper.GetString("oidc.redirect_url")
	if rawRedirectUrl == "" {
		err = errors.Join(err, fmt.Errorf("oidc.redirect_url is not set"))
	}

	clientId := viper.GetString("oidc.client_id")
	if clientId == "" {
		err = errors.Join(err, fmt.Errorf("oidc.client_id is not set"))
	}

	clientSecret := viper.GetString("oidc.client_secret")
	if clientSecret == "" {
		err = errors.Join(err, fmt.Errorf("oidc.client_secret is not set"))
	}

	audience := viper.GetString("oidc.audience")
	if audience == "" {
		err = errors.Join(err, fmt.Errorf("oidc.audience is not set"))
	}

	rawIssuerUrl := viper.GetString("oidc.issuer_url")
	if rawIssuerUrl == "" {
		err = errors.Join(err, fmt.Errorf("oidc.issuer_url is not set"))
	}

	scopes := viper.GetStringSlice("oidc.scopes")

	var redirectUrl *url.URL
	if rawRedirectUrl != "" {
		var parseErr error
		redirectUrl, parseErr = url.Parse(rawRedirectUrl)
		if parseErr != nil {
			err = errors.Join(err, parseErr)
		}
	}

	var issuerUrl *url.URL
	if rawIssuerUrl != "" {
		var parseErr error
		issuerUrl, parseErr = url.Parse(rawIssuerUrl)
		if parseErr != nil {
			err = errors.Join(err, parseErr)
		}
	}

	if err != nil {
		return nil, err
	}

	return &OidcConfig{
		IssuerURL:    *issuerUrl,
		ClientID:     clientId,
		ClientSecret: clientSecret,
		RedirectUrl:  *redirectUrl,
		Audience:     audience,
		Scopes:       scopes,
	}, nil
}
