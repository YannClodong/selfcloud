package utils

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jwx-go/jwkfetch/v4"
	"github.com/lestrrat-go/httprc/v3"
	_ "github.com/lestrrat-go/httprc/v3"
)

type OidcWellKwnown struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	JwksUri               string `json:"jwks_uri"`
}

type IOidcClient interface {
	GenerateLoginUrl(returnTo string, scopes []string) (*OidcLoginRequestParams, error)
	HandleCallback(code, state string, session OidcLoginSession) (*OidcTokenResponse, error)
	DecryptAccessToken(token string) (*OidcTokenData, error)
	RefreshToken(refreshToken string) (*OidcTokenResponse, error)
}

type OidcClientConfig struct {
	ClientID     string
	ClientSecret string
	RedirectUrl  url.URL
	IssuerURL    url.URL
	Scopes       []string
}

type OidcClient struct {
	config             *OidcClientConfig
	_wellKnown         *OidcWellKwnown
	_wellKnownExpireAt time.Time
	_wellKnowning      *sync.Mutex

	keyCache *jwkfetch.Cache
}

type RefreshTokenData struct {
	RefreshToken string `json:"refresh_token"`
	Exp          int    `json:"expires_at"`
}

type OidcTokenResponse struct {
	TokenType             string `json:"token_type"`
	AccessToken           string `json:"access_token"`
	ExpiresIn             int    `json:"expires_in"`
	RefreshToken          string `json:"refresh_token,omitempty"`
	RefreshTokenExpiresIn int    `json:"refresh_token_expires_in,omitempty"`
}

type OidcTokenData struct {
	Iat               int    `json:"iat"`
	Subject           string `json:"sub"`
	Expires           int    `json:"exp"`
	Email             string `json:"email,omitempty"`
	PreferredUsername string `json:"preferred_username,omitempty"`
	Scopes            string `json:"scope,omitempty"`
}

func NewOidcClient(ctx context.Context, config *OidcClientConfig) (*OidcClient, error) {
	client := OidcClient{
		config:        config,
		_wellKnowning: &sync.Mutex{},
	}

	wellKnown, err := client.GetWellKnown()
	if err != nil {
		return nil, err
	}

	cache, _ := jwkfetch.NewCache(ctx, httprc.NewClient())
	err = cache.Register(ctx, wellKnown.JwksUri,
		jwkfetch.WithMinInterval(15*time.Minute),
	)
	if err != nil {
		return nil, err
	}

	return &client, nil
}

func (c *OidcClient) GetWellKnown() (*OidcWellKwnown, error) {
	c._wellKnowning.Lock()
	defer c._wellKnowning.Unlock()
	if c._wellKnown != nil && time.Now().Before(c._wellKnownExpireAt) {
		return c._wellKnown, nil
	}
	response, err := http.Get(c.config.IssuerURL.String() + "/.well-known/openid-configuration")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch well-known configuration: %s", response.Status)
	}

	var wellKnown OidcWellKwnown
	if err := json.NewDecoder(response.Body).Decode(&wellKnown); err != nil {
		return nil, err
	}

	c._wellKnown = &wellKnown
	c._wellKnownExpireAt = time.Now().Add(5 * time.Minute)
	return c._wellKnown, nil
}

type OidcLoginSession struct {
	State        string `json:"state"`
	CodeVerifier string `json:"code_verifier"`
	RedirectURI  string `json:"redirect_uri"`
}

type OidcLoginRequestParams struct {
	Url           string
	CodeChallenge string
	Session       OidcLoginSession
}

func GeneratePKCEChallenge() (string, string, error) {
	verifierBytes := make([]byte, 32)
	_, err := rand.Read(verifierBytes)
	if err != nil {
		return "", "", err
	}
	verifier := base64.RawURLEncoding.EncodeToString(verifierBytes)

	hash := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(hash[:])

	return verifier, challenge, nil
}

func (c *OidcClient) GenerateLoginUrl(returnTo string, scopes []string) (*OidcLoginRequestParams, error) {
	wellKnown, err := c.GetWellKnown()
	if err != nil {
		return nil, err
	}

	var requestScopes map[string]struct{} = make(map[string]struct{})
	for _, scope := range scopes {
		requestScopes[scope] = struct{}{}
	}

	for _, scope := range c.config.Scopes {
		requestScopes[scope] = struct{}{}
	}

	redirectUrl := c.config.RedirectUrl
	query := redirectUrl.Query()
	query.Set("return_to", returnTo)
	redirectUrl.RawQuery = query.Encode()
	redirectURI := redirectUrl.String()

	resultUrl, err := url.Parse(wellKnown.AuthorizationEndpoint)
	if err != nil {
		return nil, err
	}

	state := base64.RawURLEncoding.EncodeToString([]byte(time.Now().String()))

	verifier, challenge, err := GeneratePKCEChallenge()
	if err != nil {
		return nil, err
	}

	queries := url.Values{}
	queries.Set("client_id", c.config.ClientID)
	queries.Set("redirect_uri", redirectURI)
	queries.Set("response_type", "code")
	queries.Set("scope", strings.Join(slices.Collect(maps.Keys(requestScopes)), " "))
	queries.Set("code_challenge_method", "S256")
	queries.Set("code_challenge", challenge)
	queries.Set("state", state)
	resultUrl.RawQuery = queries.Encode()

	return &OidcLoginRequestParams{
		Url:           resultUrl.String(),
		CodeChallenge: challenge,
		Session: OidcLoginSession{
			State:        state,
			CodeVerifier: verifier,
			RedirectURI:  redirectURI,
		},
	}, nil
}

func (c *OidcClient) HandleCallback(code string, state string, session OidcLoginSession) (*OidcTokenResponse, error) {
	wellKnown, err := c.GetWellKnown()
	if err != nil {
		return nil, err
	}

	requestUrl, err := url.Parse(wellKnown.TokenEndpoint)
	if err != nil {
		return nil, err
	}

	if state != session.State {
		return nil, fmt.Errorf("invalid state")
	}
	if session.RedirectURI == "" {
		return nil, fmt.Errorf("invalid login session: missing redirect URI")
	}

	form := url.Values{
		"grant_type":    []string{"authorization_code"},
		"code":          []string{code},
		"redirect_uri":  []string{session.RedirectURI},
		"client_id":     []string{c.config.ClientID},
		"client_secret": []string{c.config.ClientSecret},
		"code_verifier": []string{session.CodeVerifier},
	}

	request := http.Request{
		Method: "POST",
		URL:    requestUrl,
		Header: http.Header{
			"Content-Type": []string{"application/x-www-form-urlencoded"},
		},
		Body: io.NopCloser(strings.NewReader(form.Encode())),
	}
	resp, err := http.DefaultClient.Do(&request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token endpoint returned status: %s, body: %s", resp.Status, string(body))
	}

	var tokenResponse OidcTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return nil, err
	}

	return &tokenResponse, nil
}

func (c *OidcClient) DecryptAccessToken(token string) (*OidcTokenData, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT token")
	}

	decoded, err := Decode(parts[1])
	if err != nil {
		return nil, err
	}

	var claims OidcTokenData
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return nil, err
	}

	return &claims, nil
}

func (c *OidcClient) RefreshToken(refreshToken string) (*OidcTokenResponse, error) {
	wellKnown, err := c.GetWellKnown()
	if err != nil {
		return nil, err
	}

	requestUrl, err := url.Parse(wellKnown.TokenEndpoint)
	if err != nil {
		return nil, err
	}

	form := url.Values{
		"grant_type":    []string{"refresh_token"},
		"refresh_token": []string{refreshToken},
		"client_id":     []string{c.config.ClientID},
		"client_secret": []string{c.config.ClientSecret},
	}

	request := http.Request{
		Method: "POST",
		URL:    requestUrl,
		Header: http.Header{
			"Content-Type": []string{"application/x-www-form-urlencoded"},
		},
		Body: io.NopCloser(strings.NewReader(form.Encode())),
	}
	resp, err := http.DefaultClient.Do(&request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token endpoint returned status: %s, body: %s", resp.Status, string(body))
	}

	var tokenResponse OidcTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return nil, err
	}

	return &tokenResponse, nil
}
