package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/YannClodong/selfcloud/selfcloud_backend/config"
	database_users "github.com/YannClodong/selfcloud/selfcloud_backend/database/users"
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
	"github.com/auth0/go-jwt-middleware/v3/core"
	"github.com/auth0/go-jwt-middleware/v3/jwks"
	"github.com/auth0/go-jwt-middleware/v3/validator"
)

type IAuthenticationService interface {
	Middleware(next http.Handler) http.Handler
	GetSessionData(ctx context.Context) (*SessionData, error)
}

type AuthenticationService struct {
	oidcClient     utils.IOidcClient
	logger         *slog.Logger
	validator      *validator.Validator
	userRepository database_users.IEnsureUserHandler
	secureCookie   ISecureCookie
	debug          bool
}

var _ IAuthenticationService = (*AuthenticationService)(nil)

type sessionCookie struct {
	Sub            string   `json:"sub"`
	Email          string   `json:"email,omitempty"`
	Username       string   `json:"username,omitempty"`
	Scopes         []string `json:"scopes,omitempty"`
	OrganizationID *string  `json:"organization_id,omitempty"`
}

type sessionDataKey struct{}
type SessionData struct {
	Sub            string
	Email          string
	Username       string
	Scopes         []string
	OrganizationID *string
}

func (s *SessionData) HasScope(scope string) bool {
	for _, s := range s.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

func NewAuthenticationService(oidcClient utils.IOidcClient, secureCookie ISecureCookie, userRepository database_users.IEnsureUserHandler, config config.SelfcloudConfig, logger *slog.Logger) (*AuthenticationService, error) {

	provider, err := jwks.NewCachingProvider(
		jwks.WithIssuerURL(&config.OidcConfig.IssuerURL),
		jwks.WithCacheTTL(5*time.Minute),
	)
	if err != nil {
		return nil, err
	}

	jwtValidator, err := validator.New(
		validator.WithKeyFunc(provider.KeyFunc),
		validator.WithAlgorithm(validator.RS256),
		validator.WithIssuer(config.OidcConfig.IssuerURL.String()),
		validator.WithAudience(config.OidcConfig.Audience),
	)
	if err != nil {
		return nil, err
	}

	return &AuthenticationService{
		oidcClient:     oidcClient,
		logger:         logger,
		validator:      jwtValidator,
		userRepository: userRepository,
		secureCookie:   secureCookie,
		debug:          config.Debug,
	}, nil
}

func (a *AuthenticationService) _handleLogin(w http.ResponseWriter, r *http.Request) {
	returnsTo := r.URL.Query().Get("return_to")
	scopesStr := r.URL.Query().Get("scopes")

	var scopes []string
	if scopesStr != "" {
		scopes = strings.Split(scopesStr, ",")
	}

	redirection, err := a.oidcClient.GenerateLoginUrl(returnsTo, scopes)
	if err != nil {
		a.logger.Error("failed to generate login URL", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}

	loginSessionBytes, err := json.Marshal(redirection.Session)
	if err != nil {
		a.logger.Error("failed to marshal login session", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}

	err = a.secureCookie.AddCookie(w, "login_session", string(loginSessionBytes), 300)
	if err != nil {
		a.logger.Error("failed to add login session cookie", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, redirection.Url, http.StatusFound)
}

func (a *AuthenticationService) _handleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	returnsTo := r.URL.Query().Get("return_to")
	state := r.URL.Query().Get("state")
	errorType := r.URL.Query().Get("error")
	errorDescription := r.URL.Query().Get("error_description")

	if errorType != "" {
		a.logger.Error("authentication error", "error", errorType, "error_description", errorDescription)
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		return
	}

	if code == "" || returnsTo == "" || state == "" {
		a.logger.Error("missing required query parameters", "code", code, "returnsTo", returnsTo, "state", state)
		http.Error(w, "authentication failed", http.StatusBadRequest)
		return
	}

	loginSessionCookie, err := a.secureCookie.ReadCookie(r, "login_session")
	if err != nil {
		a.logger.Error("missing login session cookie", "error", err)
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		return
	}

	var loginSession utils.OidcLoginSession
	if err := json.Unmarshal([]byte(loginSessionCookie), &loginSession); err != nil {
		a.logger.Error("failed to unmarshal login session cookie", "error", err)
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		return
	}

	resp, err := a.oidcClient.HandleCallback(code, state, loginSession)
	if err != nil {
		a.logger.Error("failed to handle callback", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}

	data, err := a.oidcClient.DecryptAccessToken(resp.AccessToken)
	if err != nil {
		a.logger.Error("failed to decrypt access token", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}
	err = a.userRepository.EnsureUser(r.Context(), &database_users.UserEntity{
		ID:    data.Subject,
		Email: data.Email,
		Name:  data.PreferredUsername,
	})
	if err != nil {
		a.logger.Error("failed to ensure user", "error", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	a._setSessionCookie(r.Context(), w, resp)
	http.Redirect(w, r, returnsTo, http.StatusFound)
}

func (a *AuthenticationService) _refreshToken(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := a.secureCookie.ReadCookie(r, "RefreshToken")
	if err != nil {
		a.logger.Error("missing refresh token")
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		return
	}

	resp, err := a.oidcClient.RefreshToken(refreshToken)
	if err != nil {
		a.logger.Error("failed to refresh token", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}
	a._setSessionCookie(r.Context(), w, resp)
}

func (a *AuthenticationService) _setSessionCookie(ctx context.Context, w http.ResponseWriter, tokenResponse *utils.OidcTokenResponse) {
	decryptedToken, err := a.oidcClient.DecryptAccessToken(tokenResponse.AccessToken)
	if err != nil {
		a.logger.Error("failed to decrypt access token", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}

	user, err := a.userRepository.GetByID(ctx, decryptedToken.Subject)
	if err != nil {
		a.logger.Error("failed to get user by ID", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}

	var organizationId *string
	if user.OrganizationID != nil {
		organizationId = utils.Ptr(user.OrganizationID.String())
	}

	session := sessionCookie{
		Sub:            decryptedToken.Subject,
		Email:          decryptedToken.Email,
		Username:       decryptedToken.PreferredUsername,
		Scopes:         strings.Split(decryptedToken.Scopes, " "),
		OrganizationID: organizationId,
	}
	sessionValue, err := json.Marshal(session)
	if err != nil {
		a.logger.Error("failed to marshal session cookie", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}

	if err := a.secureCookie.AddCookie(w, "RefreshToken", tokenResponse.RefreshToken, tokenResponse.RefreshTokenExpiresIn); err != nil {
		a.logger.Error("failed to encrypt refresh token", "error", err)
		http.Error(w, "authentication failed", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "accessToken",
		Value:    tokenResponse.AccessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   !a.debug,
		MaxAge:   tokenResponse.RefreshTokenExpiresIn,
	})
	http.SetCookie(w, &http.Cookie{
		Name:   "session",
		Path:   "/",
		Value:  url.QueryEscape(string(sessionValue)),
		MaxAge: tokenResponse.RefreshTokenExpiresIn,
	})
}

func (a *AuthenticationService) _getAccessToken(r *http.Request) (*string, error) {
	var token *string

	tokenCookie, _ := r.Cookie("accessToken")
	tokenHeader, _ := r.Header["Authorization"]
	if tokenHeader != nil {
		token = &tokenHeader[0]
		if !strings.HasPrefix(*token, "Bearer ") {
			return nil, errors.New("authorization header malformed")
		} else {
			*token = strings.TrimPrefix(*token, "Bearer ")
		}
	} else if tokenCookie != nil {
		token = &tokenCookie.Value
	}

	return token, nil
}

func (a *AuthenticationService) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/login" {
			a._handleLogin(w, r)
			return
		} else if r.URL.Path == "/api/callback" {
			a._handleCallback(w, r)
			return
		}

		// Retrieve token from request
		tokenPtr, err := a._getAccessToken(r)
		if err != nil {
			a.logger.Error("failed to get access token", "error", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		token := ""
		if tokenPtr != nil {
			token = *tokenPtr
		}
		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Validate token
		_, err = a.validator.ValidateToken(r.Context(), token)
		if err != nil {
			// Refresh token if has expired
			var validationErr *core.ValidationError
			if errors.As(err, &validationErr) && validationErr.Code == core.ErrorCodeTokenExpired {
				a._refreshToken(w, r)
				return
			}
			a.logger.Error("jwt token validation failed", "error", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		data, err := a.oidcClient.DecryptAccessToken(token)
		if err != nil {
			a.logger.Error("failed to decrypt access token", "error", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), sessionDataKey{}, &SessionData{
			Sub:      data.Subject,
			Email:    data.Email,
			Username: data.PreferredUsername,
			Scopes:   strings.Split(data.Scopes, " "),
		})

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *AuthenticationService) GetSessionData(ctx context.Context) (*SessionData, error) {
	data, ok := ctx.Value(sessionDataKey{}).(*SessionData)
	if !ok || data == nil {
		return nil, errors.New("no session data found")
	}
	return data, nil
}

func EnsureScopes(ctx context.Context, auth IAuthenticationService, requiredScopes ...string) (bool, error) {
	sessionData, err := auth.GetSessionData(ctx)
	if err != nil {
		return false, err
	}
	for _, scope := range requiredScopes {
		found := false
		for _, s := range sessionData.Scopes {
			if s == scope {
				found = true
				break
			}
		}
		if !found {
			return false, nil
		}
	}
	return true, nil
}
