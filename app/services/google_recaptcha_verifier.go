package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	contractlog "github.com/goravel/framework/contracts/log"
)

type GoogleRecaptchaVerifier struct {
	client   *http.Client
	endpoint string
	secret   string
}

func NewGoogleRecaptchaVerifier(
	client *http.Client,
	endpoint string,
	secret string,
) *GoogleRecaptchaVerifier {
	return &GoogleRecaptchaVerifier{
		client:   client,
		endpoint: endpoint,
		secret:   secret,
	}
}

func (v *GoogleRecaptchaVerifier) Verify(
	token string,
	remoteIP string,
) (RecaptchaProviderResult, error) {
	form := url.Values{
		"secret":   []string{v.secret},
		"response": []string{token},
	}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	request, err := http.NewRequest(
		http.MethodPost,
		v.endpoint,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return RecaptchaProviderResult{}, ErrRecaptchaProviderUnavailable
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := v.client.Do(request)
	if err != nil {
		return RecaptchaProviderResult{}, ErrRecaptchaProviderUnavailable
	}
	defer func() {
		_ = response.Body.Close()
	}()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return RecaptchaProviderResult{}, ErrRecaptchaProviderUnavailable
	}

	payload := struct {
		Success bool    `json:"success"`
		Score   float64 `json:"score"`
		Action  string  `json:"action"`
	}{}
	decoder := json.NewDecoder(io.LimitReader(response.Body, 64*1024))
	if err := decoder.Decode(&payload); err != nil {
		return RecaptchaProviderResult{}, ErrRecaptchaProviderUnavailable
	}

	return RecaptchaProviderResult{
		Success: payload.Success,
		Score:   payload.Score,
		Action:  payload.Action,
	}, nil
}

type LogRecaptchaAlerts struct {
	logger contractlog.Log
}

func NewLogRecaptchaAlerts(logger contractlog.Log) *LogRecaptchaAlerts {
	return &LogRecaptchaAlerts{logger: logger}
}

func (a *LogRecaptchaAlerts) RecaptchaProviderUnavailable(action string) {
	a.logger.Warning(
		"reCAPTCHA provider unavailable; request temporarily allowed",
		contractlog.Data{
			"event":  "recaptcha_provider_unavailable",
			"action": fmt.Sprint(action),
		},
	)
}
