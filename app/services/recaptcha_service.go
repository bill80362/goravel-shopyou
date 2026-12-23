package services

import (
	"errors"
	"strings"
)

var (
	ErrRecaptchaConfiguration       = errors.New("reCAPTCHA 設定不完整")
	ErrRecaptchaProviderUnavailable = errors.New("reCAPTCHA provider 暫時無法使用")
	ErrRecaptchaRejected            = errors.New("reCAPTCHA 驗證未通過")
)

type RecaptchaActionPolicy struct {
	Enabled   bool
	Threshold float64
}

type RecaptchaPolicy struct {
	Licensed  bool
	SiteKey   string
	SecretKey string
	Actions   map[string]RecaptchaActionPolicy
}

type RecaptchaProviderResult struct {
	Success bool
	Score   float64
	Action  string
}

type RecaptchaVerifier interface {
	Verify(token string, remoteIP string) (RecaptchaProviderResult, error)
}

type RecaptchaAlertReporter interface {
	RecaptchaProviderUnavailable(action string)
}

type RecaptchaEvaluation struct {
	Required bool
	Allowed  bool
	Degraded bool
	Score    float64
}

type RecaptchaService struct {
	policy   RecaptchaPolicy
	verifier RecaptchaVerifier
	alerts   RecaptchaAlertReporter
}

func NewRecaptchaService(
	policy RecaptchaPolicy,
	verifier RecaptchaVerifier,
	alerts RecaptchaAlertReporter,
) *RecaptchaService {
	return &RecaptchaService{
		policy:   policy,
		verifier: verifier,
		alerts:   alerts,
	}
}

func (s *RecaptchaService) Evaluate(
	action string,
	token string,
) (RecaptchaEvaluation, error) {
	return s.EvaluateForIP(action, token, "")
}

func (s *RecaptchaService) EvaluateForIP(
	action string,
	token string,
	remoteIP string,
) (RecaptchaEvaluation, error) {
	actionPolicy, exists := s.policy.Actions[action]
	if !s.policy.Licensed || !exists || !actionPolicy.Enabled {
		return RecaptchaEvaluation{Allowed: true}, nil
	}
	if strings.TrimSpace(s.policy.SiteKey) == "" ||
		strings.TrimSpace(s.policy.SecretKey) == "" ||
		actionPolicy.Threshold < 0 ||
		actionPolicy.Threshold > 1 {
		return RecaptchaEvaluation{}, ErrRecaptchaConfiguration
	}

	evaluation := RecaptchaEvaluation{Required: true}
	if strings.TrimSpace(token) == "" {
		return evaluation, nil
	}
	result, err := s.verifier.Verify(token, remoteIP)
	if errors.Is(err, ErrRecaptchaProviderUnavailable) {
		if s.alerts != nil {
			s.alerts.RecaptchaProviderUnavailable(action)
		}
		evaluation.Allowed = true
		evaluation.Degraded = true
		return evaluation, nil
	}
	if err != nil {
		return evaluation, err
	}

	evaluation.Score = result.Score
	evaluation.Allowed = result.Success &&
		result.Action == action &&
		result.Score >= actionPolicy.Threshold
	return evaluation, nil
}

func (s *RecaptchaService) IsRequired(action string) bool {
	policy, exists := s.policy.Actions[action]
	return s.policy.Licensed && exists && policy.Enabled
}

func (s *RecaptchaService) SiteKey() string {
	return s.policy.SiteKey
}
