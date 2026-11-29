package services

import (
	"context"
	"log/slog"

	"github.com/YannClodong/selfcloud/selfcloud_backend/config"
	"github.com/YannClodong/selfcloud/selfcloud_backend/database"
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
)

type Services struct {
	Logger                *slog.Logger
	Config                *config.SelfcloudConfig
	Repositories          *database.Repositories
	AuthenticationService IAuthenticationService
	SecureCookie          ISecureCookie
	FrontendService       IFrontendService
}

func NewServices(ctx context.Context, logger *slog.Logger, config *config.SelfcloudConfig, repositories *database.Repositories) (*Services, error) {
	secureCookie, err := NewSecureCookie(config.CookieKey, config.Debug)
	if err != nil {
		return nil, err
	}

	oidcClient, err := utils.NewOidcClient(ctx, &utils.OidcClientConfig{
		ClientID:     config.OidcConfig.ClientID,
		ClientSecret: config.OidcConfig.ClientSecret,
		IssuerURL:    config.OidcConfig.IssuerURL,
		RedirectUrl:  config.OidcConfig.RedirectUrl,
		Scopes:       config.OidcConfig.Scopes,
	})
	if err != nil {
		return nil, err
	}

	authenticationService, err := NewAuthenticationService(oidcClient, secureCookie, repositories.UserRepository, *config, logger.WithGroup("auth"))
	if err != nil {
		return nil, err
	}

	return &Services{
		Logger:                logger,
		Config:                config,
		Repositories:          repositories,
		AuthenticationService: authenticationService,
		SecureCookie:          secureCookie,
		FrontendService:       NewFrontendService(config.FrontendStaticPath),
	}, nil
}
