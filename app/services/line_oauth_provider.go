package services

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"encoding/json"
)

var ErrLineOAuthUnavailable = errors.New("LINE Login 暫時無法使用")

type LineOAuthConfig struct {
	ChannelID     string
	ChannelSecret string
	CallbackURL   string
	AuthorizeURL  string
	TokenURL      string
	VerifyURL     string
	Client        *http.Client
}

type LineProfile struct {
	Subject string `json:"sub"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Nonce   string `json:"nonce"`
}

type LineOAuthProvider struct {
	config LineOAuthConfig
}

func NewLineOAuthProvider(config LineOAuthConfig) *LineOAuthProvider {
	return &LineOAuthProvider{config: config}
}

func (p *LineOAuthProvider) AuthorizationURL(state string, nonce string) (string, error) {
	authorizationURL, err := url.Parse(p.config.AuthorizeURL)
	if err != nil {
		return "", ErrLineOAuthUnavailable
	}
	query := authorizationURL.Query()
	query.Set("response_type", "code")
	query.Set("client_id", p.config.ChannelID)
	query.Set("redirect_uri", p.config.CallbackURL)
	query.Set("scope", "openid profile email")
	query.Set("state", state)
	query.Set("nonce", nonce)
	authorizationURL.RawQuery = query.Encode()

	return authorizationURL.String(), nil
}

func (p *LineOAuthProvider) Exchange(code string) (*LineProfile, error) {
	tokenForm := url.Values{
		"grant_type":    []string{"authorization_code"},
		"code":          []string{code},
		"redirect_uri":  []string{p.config.CallbackURL},
		"client_id":     []string{p.config.ChannelID},
		"client_secret": []string{p.config.ChannelSecret},
	}
	tokenResponse, err := p.postForm(p.config.TokenURL, tokenForm)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tokenResponse.Body.Close()
	}()
	tokenPayload := struct {
		IDToken string `json:"id_token"`
	}{}
	if err := decodeLineResponse(tokenResponse, &tokenPayload); err != nil ||
		tokenPayload.IDToken == "" {
		return nil, ErrLineOAuthUnavailable
	}

	verifyResponse, err := p.postForm(
		p.config.VerifyURL,
		url.Values{
			"id_token":  []string{tokenPayload.IDToken},
			"client_id": []string{p.config.ChannelID},
		},
	)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = verifyResponse.Body.Close()
	}()
	profile := &LineProfile{}
	if err := decodeLineResponse(verifyResponse, profile); err != nil ||
		profile.Subject == "" {
		return nil, ErrLineOAuthUnavailable
	}

	return profile, nil
}

func (p *LineOAuthProvider) postForm(
	endpoint string,
	form url.Values,
) (*http.Response, error) {
	request, err := http.NewRequest(
		http.MethodPost,
		endpoint,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return nil, ErrLineOAuthUnavailable
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := p.config.Client.Do(request)
	if err != nil {
		return nil, ErrLineOAuthUnavailable
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		_ = response.Body.Close()
		return nil, ErrLineOAuthUnavailable
	}

	return response, nil
}

func decodeLineResponse(response *http.Response, target any) error {
	decoder := json.NewDecoder(io.LimitReader(response.Body, 64*1024))
	return decoder.Decode(target)
}

type LineOAuthState struct {
	State     string
	Nonce     string
	ExpiresAt time.Time
	consumed  bool
}

func NewLineOAuthState(now time.Time, ttl time.Duration) (*LineOAuthState, error) {
	state, err := randomLineValue()
	if err != nil {
		return nil, err
	}
	nonce, err := randomLineValue()
	if err != nil {
		return nil, err
	}

	return &LineOAuthState{
		State:     state,
		Nonce:     nonce,
		ExpiresAt: now.Add(ttl).UTC(),
	}, nil
}

func (s *LineOAuthState) Validate(callbackState string, now time.Time) error {
	if s.consumed || s.State != callbackState || !s.ExpiresAt.After(now) {
		return ErrLineOAuthUnavailable
	}
	return nil
}

func (s *LineOAuthState) Consume(callbackState string, now time.Time) error {
	if err := s.Validate(callbackState, now); err != nil {
		return err
	}
	s.consumed = true
	return nil
}

func randomLineValue() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}
