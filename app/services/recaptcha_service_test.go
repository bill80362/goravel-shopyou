package services_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/services"
)

func TestRecaptchaPolicySkipsUnauthorizedAndDisabledActions(t *testing.T) {
	t.Parallel()

	verifier := &recordingRecaptchaVerifier{}
	alerts := &recordingRecaptchaAlerts{}
	policy := services.RecaptchaPolicy{
		Licensed:  false,
		SiteKey:   "site-key",
		SecretKey: "secret-key",
		Actions: map[string]services.RecaptchaActionPolicy{
			"register": {Enabled: true, Threshold: 0.5},
		},
	}
	service := services.NewRecaptchaService(policy, verifier, alerts)

	result, err := service.Evaluate("register", "token")
	require.NoError(t, err)
	require.False(t, result.Required)
	require.True(t, result.Allowed)
	require.Zero(t, verifier.Calls)

	policy.Licensed = true
	policy.Actions["register"] = services.RecaptchaActionPolicy{Enabled: false, Threshold: 0.5}
	result, err = services.NewRecaptchaService(policy, verifier, alerts).Evaluate("register", "token")
	require.NoError(t, err)
	require.False(t, result.Required)
	require.True(t, result.Allowed)
	require.Zero(t, verifier.Calls)
}

func TestRecaptchaPolicyRejectsMissingConfiguration(t *testing.T) {
	t.Parallel()

	policy := services.RecaptchaPolicy{
		Licensed: true,
		Actions: map[string]services.RecaptchaActionPolicy{
			"register": {Enabled: true, Threshold: 0.5},
		},
	}
	_, err := services.NewRecaptchaService(
		policy,
		&recordingRecaptchaVerifier{},
		&recordingRecaptchaAlerts{},
	).Evaluate("register", "token")
	require.ErrorIs(t, err, services.ErrRecaptchaConfiguration)
}

func TestRecaptchaPolicyFailsClosedForScoreAndInvalidToken(t *testing.T) {
	t.Parallel()

	lowScore := &recordingRecaptchaVerifier{
		Results: []services.RecaptchaProviderResult{{Success: true, Score: 0.4, Action: "login"}},
	}
	policy := services.RecaptchaPolicy{
		Licensed:  true,
		SiteKey:   "site-key",
		SecretKey: "secret-key",
		Actions: map[string]services.RecaptchaActionPolicy{
			"login": {Enabled: true, Threshold: 0.5},
		},
	}
	result, err := services.NewRecaptchaService(
		policy,
		lowScore,
		&recordingRecaptchaAlerts{},
	).Evaluate("login", "token")
	require.NoError(t, err)
	require.False(t, result.Allowed)
	require.True(t, result.Required)

	invalid := &recordingRecaptchaVerifier{
		Results: []services.RecaptchaProviderResult{{Success: false, Score: 0.9, Action: "login"}},
	}
	result, err = services.NewRecaptchaService(
		policy,
		invalid,
		&recordingRecaptchaAlerts{},
	).Evaluate("login", "token")
	require.NoError(t, err)
	require.False(t, result.Allowed)
}

func TestRecaptchaPolicyFailsOpenAndAlertsOnProviderOutage(t *testing.T) {
	t.Parallel()

	verifier := &recordingRecaptchaVerifier{
		Errors: []error{services.ErrRecaptchaProviderUnavailable},
	}
	alerts := &recordingRecaptchaAlerts{}
	policy := services.RecaptchaPolicy{
		Licensed:  true,
		SiteKey:   "site-key",
		SecretKey: "secret-key",
		Actions: map[string]services.RecaptchaActionPolicy{
			"login": {Enabled: true, Threshold: 0.5},
		},
	}
	result, err := services.NewRecaptchaService(policy, verifier, alerts).Evaluate("login", "token")
	require.NoError(t, err)
	require.True(t, result.Allowed)
	require.True(t, result.Degraded)
	require.Len(t, alerts.Actions, 1)
}

type recordingRecaptchaVerifier struct {
	Results []services.RecaptchaProviderResult
	Errors  []error
	Calls   int
}

func (v *recordingRecaptchaVerifier) Verify(
	_ string,
	_ string,
) (services.RecaptchaProviderResult, error) {
	index := v.Calls
	v.Calls++
	if index < len(v.Errors) && v.Errors[index] != nil {
		return services.RecaptchaProviderResult{}, v.Errors[index]
	}
	if index < len(v.Results) {
		return v.Results[index], nil
	}
	return services.RecaptchaProviderResult{}, errors.New("unexpected recaptcha call")
}

type recordingRecaptchaAlerts struct {
	Actions []string
}

func (a *recordingRecaptchaAlerts) RecaptchaProviderUnavailable(action string) {
	a.Actions = append(a.Actions, action)
}
