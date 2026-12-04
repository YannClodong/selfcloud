package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/YannClodong/selfcloud/selfcloud_backend/config"
	database_users "github.com/YannClodong/selfcloud/selfcloud_backend/database/users"
	"github.com/YannClodong/selfcloud/selfcloud_backend/utils"
	"github.com/auth0/go-jwt-middleware/v3/validator"
	"github.com/golang-jwt/jwt/v5"
)

const (
	testIssuer   = "https://issuer.example"
	testAudience = "test-client"
)

var testSigningKey = []byte("a-test-secret-with-at-least-32-bytes")

type mockOIDCClient struct {
	generateLoginURL func(string, []string) (*utils.OidcLoginRequestParams, error)
	handleCallback   func(string, string, utils.OidcLoginSession) (*utils.OidcTokenResponse, error)
	decryptToken     func(string) (*utils.OidcTokenData, error)
	refreshToken     func(string) (*utils.OidcTokenResponse, error)
}

func (m *mockOIDCClient) GenerateLoginUrl(returnTo string, scopes []string) (*utils.OidcLoginRequestParams, error) {
	if m.generateLoginURL == nil {
		return nil, errors.New("unexpected GenerateLoginUrl call")
	}
	return m.generateLoginURL(returnTo, scopes)
}

func (m *mockOIDCClient) HandleCallback(code, state string, session utils.OidcLoginSession) (*utils.OidcTokenResponse, error) {
	if m.handleCallback == nil {
		return nil, errors.New("unexpected HandleCallback call")
	}
	return m.handleCallback(code, state, session)
}

func (m *mockOIDCClient) DecryptAccessToken(token string) (*utils.OidcTokenData, error) {
	if m.decryptToken == nil {
		return nil, errors.New("unexpected DecryptAccessToken call")
	}
	return m.decryptToken(token)
}

func (m *mockOIDCClient) RefreshToken(refreshToken string) (*utils.OidcTokenResponse, error) {
	if m.refreshToken == nil {
		return nil, errors.New("unexpected RefreshToken call")
	}
	return m.refreshToken(refreshToken)
}

type mockSecureCookie struct {
	readValue  string
	readErr    error
	addErr     error
	addedName  string
	addedValue string
	addedAge   int
}

type mockUserRepository struct{}

func (mockUserRepository) EnsureUser(context.Context, *database_users.UserEntity) error {
	return nil
}

func (mockUserRepository) GetByID(ctx context.Context, id string) (*database_users.UserEntity, error) {
	return &database_users.UserEntity{ID: id}, nil
}

func (m *mockSecureCookie) AddCookie(w http.ResponseWriter, name, value string, maxAge int) error {
	if m.addErr != nil {
		return m.addErr
	}
	m.addedName = name
	m.addedValue = value
	m.addedAge = maxAge
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: url.QueryEscape(value), Path: "/", HttpOnly: true, Secure: true, MaxAge: maxAge,
	})
	return nil
}

func (m *mockSecureCookie) ReadCookie(*http.Request, string) (string, error) {
	return m.readValue, m.readErr
}

func (m *mockSecureCookie) DeleteCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{Name: name, MaxAge: -1})
}

func newTestAuthenticationService(t *testing.T, oidc utils.IOidcClient, cookies ISecureCookie) *AuthenticationService {
	t.Helper()
	jwtValidator, err := validator.New(
		validator.WithKeyFunc(func(context.Context) (any, error) { return testSigningKey, nil }),
		validator.WithAlgorithm(validator.HS256),
		validator.WithIssuer(testIssuer),
		validator.WithAudience(testAudience),
	)
	if err != nil {
		t.Fatal(err)
	}
	return &AuthenticationService{
		oidcClient:     oidc,
		logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		validator:      jwtValidator,
		userRepository: mockUserRepository{},
		secureCookie:   cookies,
	}
}

func makeTestToken(t *testing.T, expires time.Time) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss": testIssuer,
		"aud": testAudience,
		"exp": expires.Unix(),
	}).SignedString(testSigningKey)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestNewAuthenticationService(t *testing.T) {
	t.Run("valid issuer", func(t *testing.T) {
		_, err := NewAuthenticationService(&mockOIDCClient{}, &mockSecureCookie{}, mockUserRepository{}, config.SelfcloudConfig{
			OidcConfig: &config.OidcConfig{
				IssuerURL: url.URL{Scheme: "https", Host: "issuer.example"},
				ClientID:  testAudience,
				Audience:  testAudience,
			},
		}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err != nil {
			t.Fatalf("NewAuthenticationService returned error: %v", err)
		}
	})

	t.Run("invalid issuer URL", func(t *testing.T) {
		_, err := NewAuthenticationService(&mockOIDCClient{}, &mockSecureCookie{}, mockUserRepository{}, config.SelfcloudConfig{
			OidcConfig: &config.OidcConfig{IssuerURL: url.URL{}},
		}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err == nil {
			t.Fatal("expected invalid issuer URL to be rejected")
		}
	})

	t.Run("missing audience", func(t *testing.T) {
		_, err := NewAuthenticationService(&mockOIDCClient{}, &mockSecureCookie{}, mockUserRepository{}, config.SelfcloudConfig{
			OidcConfig: &config.OidcConfig{IssuerURL: url.URL{Scheme: "https", Host: "issuer.example"}},
		}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err == nil {
			t.Fatal("expected missing audience to be rejected")
		}
	})
}

func TestAuthenticationServiceLogin(t *testing.T) {
	t.Run("redirects to generated login URL", func(t *testing.T) {
		oidc := &mockOIDCClient{
			generateLoginURL: func(returnTo string, scopes []string) (*utils.OidcLoginRequestParams, error) {
				if returnTo != "https://app.example/projects" {
					t.Errorf("returnTo = %q", returnTo)
				}
				if !reflect.DeepEqual(scopes, []string{"openid", "profile", "email"}) {
					t.Errorf("scopes = %#v", scopes)
				}
				return &utils.OidcLoginRequestParams{
					Url: "https://idp.example/login",
					Session: utils.OidcLoginSession{
						State:        "oauth-state",
						CodeVerifier: "test-verifier",
					},
				}, nil
			},
		}
		cookies := &mockSecureCookie{}
		service := newTestAuthenticationService(t, oidc, cookies)
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, httptest.NewRequest(
			http.MethodGet,
			"/api/login?return_to=https%3A%2F%2Fapp.example%2Fprojects&scopes=openid%2Cprofile%2Cemail",
			nil,
		))

		if response.Code != http.StatusFound || response.Header().Get("Location") != "https://idp.example/login" {
			t.Fatalf("got status %d and Location %q", response.Code, response.Header().Get("Location"))
		}
		if cookies.addedName != "login_session" || cookies.addedAge != 300 {
			t.Fatalf("login session cookie = %#v", cookies)
		}
	})

	t.Run("returns server error when URL generation fails", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{
			generateLoginURL: func(string, []string) (*utils.OidcLoginRequestParams, error) {
				return nil, errors.New("OIDC unavailable")
			},
		}, &mockSecureCookie{})
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/login", nil))

		if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), "authentication failed") {
			t.Fatalf("got status %d and body %q", response.Code, response.Body.String())
		}
	})
}

func TestAuthenticationServiceCallback(t *testing.T) {
	t.Run("rejects missing query parameters", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{}, &mockSecureCookie{})
		for _, path := range []string{
			"/api/callback?return_to=https%3A%2F%2Fapp.example&state=state",
			"/api/callback?code=code&state=state",
			"/api/callback?code=code&return_to=https%3A%2F%2Fapp.example",
		} {
			response := httptest.NewRecorder()
			service.Middleware(http.NotFoundHandler()).ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusBadRequest {
				t.Errorf("%s: status = %d, want %d", path, response.Code, http.StatusBadRequest)
			}
		}
	})

	t.Run("returns server error when callback fails", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{
			handleCallback: func(string, string, utils.OidcLoginSession) (*utils.OidcTokenResponse, error) {
				return nil, errors.New("invalid code")
			},
		}, &mockSecureCookie{readValue: `{"state":"state","code_verifier":"test-verifier"}`})
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, httptest.NewRequest(
			http.MethodGet, "/api/callback?code=code&return_to=https%3A%2F%2Fapp.example&state=state", nil,
		))
		if response.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
		}
	})

	t.Run("sets token and session cookies", func(t *testing.T) {
		cookies := &mockSecureCookie{readValue: `{"state":"https://app.example","code_verifier":"test-verifier"}`}
		oidc := &mockOIDCClient{
			handleCallback: func(code, state string, session utils.OidcLoginSession) (*utils.OidcTokenResponse, error) {
				if code != "authorization-code" || state != "https://app.example" {
					t.Errorf("callback args = %q, %q", code, state)
				}
				if session.State != "https://app.example" || session.CodeVerifier != "test-verifier" {
					t.Errorf("callback session = %+v", session)
				}
				return &utils.OidcTokenResponse{
					AccessToken: "access-token", RefreshToken: "refresh-token", RefreshTokenExpiresIn: 600,
				}, nil
			},
			decryptToken: func(token string) (*utils.OidcTokenData, error) {
				if token != "access-token" {
					t.Errorf("token = %q", token)
				}
				return &utils.OidcTokenData{
					Subject: "user-1", Email: "user@example.test",
					PreferredUsername: "test-user", Scopes: "openid profile",
				}, nil
			},
		}
		service := newTestAuthenticationService(t, oidc, cookies)
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, httptest.NewRequest(
			http.MethodGet,
			"/api/callback?code=authorization-code&return_to=https%3A%2F%2Fapp.example&state=https%3A%2F%2Fapp.example",
			nil,
		))

		if response.Code != http.StatusFound || response.Header().Get("Location") != "https://app.example" {
			t.Fatalf("got status %d and Location %q", response.Code, response.Header().Get("Location"))
		}
		if cookies.addedName != "RefreshToken" || cookies.addedValue != "refresh-token" || cookies.addedAge != 600 {
			t.Fatalf("refresh cookie = %#v", cookies)
		}
		gotCookies := response.Result().Cookies()
		if len(gotCookies) != 3 {
			t.Fatalf("got %d cookies, want 3", len(gotCookies))
		}
		for _, cookie := range gotCookies {
			switch cookie.Name {
			case "accessToken":
				if cookie.Value != "access-token" || !cookie.HttpOnly || !cookie.Secure || cookie.MaxAge != 600 {
					t.Errorf("unexpected access token cookie: %+v", cookie)
				}
			case "session":
				var session sessionCookie
				sessionJSON, err := url.QueryUnescape(cookie.Value)
				if err != nil {
					t.Fatalf("decode session cookie: %v", err)
				}
				if err := json.Unmarshal([]byte(sessionJSON), &session); err != nil {
					t.Fatalf("parse session cookie: %v", err)
				}
				if session.Sub != "user-1" || session.Email != "user@example.test" || session.Username != "test-user" || !reflect.DeepEqual(session.Scopes, []string{"openid", "profile"}) {
					t.Errorf("unexpected session cookie: %+v", session)
				}
			}
		}
	})

	t.Run("fails if access token cannot be decrypted", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{
			handleCallback: func(string, string, utils.OidcLoginSession) (*utils.OidcTokenResponse, error) {
				return &utils.OidcTokenResponse{AccessToken: "bad-token"}, nil
			},
			decryptToken: func(string) (*utils.OidcTokenData, error) {
				return nil, errors.New("invalid token")
			},
		}, &mockSecureCookie{readValue: `{"state":"state","code_verifier":"test-verifier"}`})
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, httptest.NewRequest(
			http.MethodGet, "/api/callback?code=code&return_to=https%3A%2F%2Fapp.example&state=state", nil,
		))
		if response.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
		}
	})

	t.Run("fails if refresh cookie cannot be encrypted", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{
			handleCallback: func(string, string, utils.OidcLoginSession) (*utils.OidcTokenResponse, error) {
				return &utils.OidcTokenResponse{AccessToken: "access-token"}, nil
			},
			decryptToken: func(string) (*utils.OidcTokenData, error) {
				return &utils.OidcTokenData{Subject: "user-1"}, nil
			},
		}, &mockSecureCookie{
			readValue: `{"state":"state","code_verifier":"test-verifier"}`,
			addErr:    errors.New("encryption failed"),
		})
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, httptest.NewRequest(
			http.MethodGet, "/api/callback?code=code&return_to=https%3A%2F%2Fapp.example&state=state", nil,
		))
		if response.Code != http.StatusInternalServerError || len(response.Result().Cookies()) != 0 {
			t.Fatalf("status = %d, cookies = %v", response.Code, response.Result().Cookies())
		}
	})
}

func TestAuthenticationServiceMiddleware(t *testing.T) {
	t.Run("valid bearer token reaches handler", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{
			decryptToken: func(string) (*utils.OidcTokenData, error) {
				return &utils.OidcTokenData{Subject: "user-1"}, nil
			},
		}, &mockSecureCookie{})
		request := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
		request.Header.Set("Authorization", "Bearer "+makeTestToken(t, time.Now().Add(time.Hour)))
		called := false
		response := httptest.NewRecorder()
		service.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			called = true
			w.WriteHeader(http.StatusNoContent)
		})).ServeHTTP(response, request)
		if response.Code != http.StatusNoContent || !called {
			t.Fatalf("status = %d, handler called = %t", response.Code, called)
		}
	})

	t.Run("valid access token cookie reaches handler", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{
			decryptToken: func(string) (*utils.OidcTokenData, error) {
				return &utils.OidcTokenData{Subject: "user-1"}, nil
			},
		}, &mockSecureCookie{})
		request := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
		request.AddCookie(&http.Cookie{Name: "accessToken", Value: makeTestToken(t, time.Now().Add(time.Hour))})
		called := false
		response := httptest.NewRecorder()
		service.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			called = true
		})).ServeHTTP(response, request)
		if response.Code != http.StatusOK || !called {
			t.Fatalf("status = %d, handler called = %t", response.Code, called)
		}
	})

	for _, tc := range []struct {
		name          string
		authorization string
	}{
		{name: "missing token"},
		{name: "invalid bearer token", authorization: "Bearer invalid"},
		{name: "invalid authorization scheme", authorization: "Basic token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := newTestAuthenticationService(t, &mockOIDCClient{}, &mockSecureCookie{})
			request := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
			if tc.authorization != "" {
				request.Header.Set("Authorization", tc.authorization)
			}
			called := false
			response := httptest.NewRecorder()
			service.Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				called = true
			})).ServeHTTP(response, request)
			if response.Code != http.StatusUnauthorized || called {
				t.Fatalf("status = %d, handler called = %t", response.Code, called)
			}
		})
	}

	t.Run("missing token does not log a parse error", func(t *testing.T) {
		var logs bytes.Buffer
		service := newTestAuthenticationService(t, &mockOIDCClient{}, &mockSecureCookie{})
		service.logger = slog.New(slog.NewTextHandler(&logs, nil))
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/projects", nil))

		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
		}
		if strings.Contains(logs.String(), "jwt token validation failed") {
			t.Fatalf("missing token was sent to the validator: %s", logs.String())
		}
	})
}

func TestAuthenticationServiceRefreshesExpiredToken(t *testing.T) {
	t.Run("missing refresh cookie is unauthorized", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{}, &mockSecureCookie{readErr: http.ErrNoCookie})
		request := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
		request.Header.Set("Authorization", "Bearer "+makeTestToken(t, time.Now().Add(-time.Hour)))
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
		}
	})

	t.Run("OIDC refresh failure returns server error", func(t *testing.T) {
		service := newTestAuthenticationService(t, &mockOIDCClient{
			refreshToken: func(token string) (*utils.OidcTokenResponse, error) {
				if token != "refresh-token" {
					t.Errorf("refresh token = %q", token)
				}
				return nil, errors.New("refresh failed")
			},
		}, &mockSecureCookie{readValue: "refresh-token"})
		request := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
		request.Header.Set("Authorization", "Bearer "+makeTestToken(t, time.Now().Add(-time.Hour)))
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, request)
		if response.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
		}
	})

	t.Run("successful refresh sets replacement cookies", func(t *testing.T) {
		cookies := &mockSecureCookie{readValue: "refresh-token"}
		service := newTestAuthenticationService(t, &mockOIDCClient{
			refreshToken: func(string) (*utils.OidcTokenResponse, error) {
				return &utils.OidcTokenResponse{
					AccessToken: "new-access-token", RefreshToken: "new-refresh-token", RefreshTokenExpiresIn: 900,
				}, nil
			},
			decryptToken: func(string) (*utils.OidcTokenData, error) {
				return &utils.OidcTokenData{Subject: "user-1"}, nil
			},
		}, cookies)
		request := httptest.NewRequest(http.MethodGet, "/api/projects", nil)
		request.Header.Set("Authorization", "Bearer "+makeTestToken(t, time.Now().Add(-time.Hour)))
		response := httptest.NewRecorder()
		service.Middleware(http.NotFoundHandler()).ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
		}
		if cookies.addedValue != "new-refresh-token" || cookies.addedAge != 900 {
			t.Fatalf("refresh cookie = %#v", cookies)
		}
	})
}
