package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"aeo-fact-verification-api-go/internal/domain"
)

type mockClaimVerifier struct {
	resp *domain.VerifyResponse
	err  error
	req  domain.VerifyRequest
}

func (m *mockClaimVerifier) VerifyClaim(_ context.Context, req domain.VerifyRequest) (*domain.VerifyResponse, error) {
	m.req = req
	return m.resp, m.err
}

func testRouter(t *testing.T, service *mockClaimVerifier, maxBody int64) http.Handler {
	t.Helper()
	v, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := NewHandler(service, v, logger, maxBody, true)
	return NewRouter(h, logger)
}

func testRouterWithLogBuffer(t *testing.T, service *mockClaimVerifier, maxBody int64, logBuffer *bytes.Buffer) http.Handler {
	t.Helper()
	v, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewTextHandler(logBuffer, nil))
	h := NewHandler(service, v, logger, maxBody, true)
	return NewRouter(h, logger)
}

func performVerifyRequest(router http.Handler, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/verify", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestVerifyClaimSuccess(t *testing.T) {
	confidence := 0.94
	service := &mockClaimVerifier{resp: &domain.VerifyResponse{Claim: "claim", Verdict: domain.VerdictSupported, Confidence: &confidence, Reasoning: "ok", Sources: []domain.Source{}}}
	router := testRouter(t, service, 32768)

	body := []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim","language":"en","country":"US","max_sources":5,"temperature":0}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/verify", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "secret", service.req.APIKey)
	require.NotNil(t, service.req.Language)
	require.Equal(t, "en", *service.req.Language)
	require.NotNil(t, service.req.Country)
	require.Equal(t, "US", *service.req.Country)
	require.NotNil(t, service.req.MaxSources)
	require.Equal(t, 5, *service.req.MaxSources)
	require.NotNil(t, service.req.Temperature)
	require.Equal(t, 0.0, *service.req.Temperature)
	require.False(t, service.req.Debug)
	bodyBytes := rec.Body.Bytes()
	var resp domain.VerifyResponse
	require.NoError(t, json.Unmarshal(bodyBytes, &resp))
	require.Equal(t, domain.VerdictSupported, resp.Verdict)
	var responseMap map[string]any
	require.NoError(t, json.Unmarshal(bodyBytes, &responseMap))
	require.NotContains(t, responseMap, "provider_raw_response")
	require.NotContains(t, responseMap, "debug")
}

func TestVerifyClaimDebugSuccessIncludesDebugAndLogRedactsSecrets(t *testing.T) {
	confidence := 0.94
	service := &mockClaimVerifier{resp: &domain.VerifyResponse{
		Claim:      "sensitive claim text",
		Verdict:    domain.VerdictSupported,
		Confidence: &confidence,
		Reasoning:  "ok",
		Sources:    []domain.Source{},
		Debug: &domain.DebugInfo{
			ProviderRawResponse:    `{"echo":"sensitive claim text"}`,
			ProviderRequestPayload: `{"input":"[REDACTED_CLAIM]","model":"gpt"}`,
			DurationMS:             12,
		},
	}}
	var logBuffer bytes.Buffer
	router := testRouterWithLogBuffer(t, service, 32768, &logBuffer)

	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"sensitive claim text","debug":true}`))

	require.Equal(t, http.StatusOK, rec.Code)
	require.True(t, service.req.Debug)
	var resp domain.VerifyResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.NotNil(t, resp.Debug)
	require.Equal(t, `{"echo":"sensitive claim text"}`, resp.Debug.ProviderRawResponse)
	require.Contains(t, resp.Debug.ProviderRequestPayload, "[REDACTED_CLAIM]")
	require.Equal(t, int64(12), resp.Debug.DurationMS)
	logText := logBuffer.String()
	require.Contains(t, logText, "provider_raw_response")
	require.Contains(t, logText, "provider_request_payload")
	require.Contains(t, logText, "provider_duration_ms")
	require.NotContains(t, logText, "secret")
	require.NotContains(t, logText, "sensitive claim text")
}

func TestVerifyClaimNonBooleanDebugValidationError(t *testing.T) {
	router := testRouter(t, &mockClaimVerifier{}, 32768)

	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim","debug":"yes"}`))

	require.Equal(t, http.StatusBadRequest, rec.Code)
	var resp domain.ValidationErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Equal(t, domain.CodeValidationError, resp.Code)
}

func TestVerifyClaimMinimalRequestLeavesOptionalFieldsNil(t *testing.T) {
	confidence := 0.94
	service := &mockClaimVerifier{resp: &domain.VerifyResponse{Claim: "claim", Verdict: domain.VerdictSupported, Confidence: &confidence, Reasoning: "ok", Sources: []domain.Source{}}}
	router := testRouter(t, service, 32768)

	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim"}`))

	require.Equal(t, http.StatusOK, rec.Code)
	require.Nil(t, service.req.Language)
	require.Nil(t, service.req.Country)
	require.Nil(t, service.req.MaxSources)
	require.Nil(t, service.req.Temperature)
	require.False(t, service.req.Debug)
}

func TestVerifyClaimValidationError(t *testing.T) {
	router := testRouter(t, &mockClaimVerifier{}, 32768)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/verify", bytes.NewReader([]byte(`{"provider":"openai"}`)))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	var resp domain.ValidationErrorResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.Equal(t, domain.CodeValidationError, resp.Code)
	require.NotEmpty(t, resp.Fields)
}

func TestVerifyClaimBodyTooLarge(t *testing.T) {
	router := testRouter(t, &mockClaimVerifier{}, 16)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/verify", bytes.NewReader([]byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"this body is too long"}`)))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestVerifyClaimServiceError(t *testing.T) {
	service := &mockClaimVerifier{err: domain.NewAppError(domain.CodeInvalidProvider, "invalid provider", domain.ErrInvalidProvider)}
	router := testRouter(t, service, 32768)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/verify", bytes.NewReader([]byte(`{"provider":"bad","model":"gpt","api_key":"secret","claim":"claim"}`)))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHealthEndpoints(t *testing.T) {
	router := testRouter(t, &mockClaimVerifier{}, 32768)
	for _, path := range []string{"/live", "/ready", "/health"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	}
}

func TestReadyNotReady(t *testing.T) {
	v, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := NewHandler(&mockClaimVerifier{}, v, logger, 32768, false)
	router := NewRouter(h, logger)

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
}

func TestRecoveryMiddleware(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := RecoveryMiddleware(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestVerifyClaimPlainInternalError(t *testing.T) {
	service := &mockClaimVerifier{err: errors.New("boom")}
	router := testRouter(t, service, 32768)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/verify", bytes.NewReader([]byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim"}`)))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestVerifyClaimProviderRawResponseMalformed(t *testing.T) {
	raw := `{"unexpected":"claim text"}`
	service := &mockClaimVerifier{err: domain.NewProviderRawResponseAppError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", domain.ErrMalformedProviderResponse, raw)}
	var logBuffer bytes.Buffer
	router := testRouterWithLogBuffer(t, service, 32768, &logBuffer)
	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim"}`))

	require.Equal(t, http.StatusBadGateway, rec.Code)
	var resp domain.ErrorResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.Equal(t, domain.CodeMalformedProviderResponse, resp.Code)
	require.Equal(t, raw, resp.ProviderRawResponse)
	require.Nil(t, resp.Debug)
	require.Contains(t, logBuffer.String(), "provider_raw_response")
	require.Contains(t, logBuffer.String(), "[REDACTED_CLAIM]")
	require.NotContains(t, logBuffer.String(), "claim text")
}

func TestVerifyClaimProviderRawResponseMalformedWithDebugUsesDebugObject(t *testing.T) {
	raw := `{"unexpected":true}`
	service := &mockClaimVerifier{err: domain.NewProviderDebugAppError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", domain.ErrMalformedProviderResponse, &domain.DebugInfo{ProviderRawResponse: raw, ProviderRequestPayload: `{"input":"[REDACTED_CLAIM]"}`, DurationMS: 9})}
	var logBuffer bytes.Buffer
	router := testRouterWithLogBuffer(t, service, 32768, &logBuffer)
	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim text","debug":true}`))

	require.Equal(t, http.StatusBadGateway, rec.Code)
	var resp domain.ErrorResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.Equal(t, domain.CodeMalformedProviderResponse, resp.Code)
	require.Empty(t, resp.ProviderRawResponse)
	require.NotNil(t, resp.Debug)
	require.Equal(t, raw, resp.Debug.ProviderRawResponse)
	require.NotContains(t, resp.Debug.ProviderRequestPayload, "api_key")
	require.NotContains(t, resp.Debug.ProviderRequestPayload, "secret")
	logText := logBuffer.String()
	require.Contains(t, logText, "provider_raw_response")
	require.Contains(t, logText, "provider_request_payload")
	require.NotContains(t, logText, "secret")
	require.NotContains(t, logText, "claim text")
}

func TestVerifyClaimProviderRawResponseUnavailable(t *testing.T) {
	raw := `{"error":{"message":"bad"}}`
	service := &mockClaimVerifier{err: domain.NewProviderRawResponseAppError(domain.CodeProviderUnavailable, "provider unavailable", domain.ErrProviderUnavailable, raw)}
	var logBuffer bytes.Buffer
	router := testRouterWithLogBuffer(t, service, 32768, &logBuffer)
	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim"}`))

	require.Equal(t, http.StatusBadGateway, rec.Code)
	var resp domain.ErrorResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	require.Equal(t, domain.CodeProviderUnavailable, resp.Code)
	require.Equal(t, raw, resp.ProviderRawResponse)
	require.Nil(t, resp.Debug)
	require.Contains(t, logBuffer.String(), "provider_raw_response")
	require.Contains(t, logBuffer.String(), fmt.Sprintf("%q", raw))
}

func TestVerifyClaimProviderTimeoutWithDebugIncludesAvailableDebug(t *testing.T) {
	service := &mockClaimVerifier{err: domain.NewProviderDebugAppError(domain.CodeProviderTimeout, "provider call timed out", domain.ErrProviderTimeout, &domain.DebugInfo{ProviderRequestPayload: `{"input":"[REDACTED_CLAIM]"}`, DurationMS: 7})}
	var logBuffer bytes.Buffer
	router := testRouterWithLogBuffer(t, service, 32768, &logBuffer)
	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim text","debug":true}`))

	require.Equal(t, http.StatusGatewayTimeout, rec.Code)
	var resp domain.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Empty(t, resp.ProviderRawResponse)
	require.NotNil(t, resp.Debug)
	require.Empty(t, resp.Debug.ProviderRawResponse)
	require.Equal(t, int64(7), resp.Debug.DurationMS)
	require.Contains(t, logBuffer.String(), "provider_request_payload")
	require.NotContains(t, logBuffer.String(), "secret")
	require.NotContains(t, logBuffer.String(), "claim text")
}

func TestVerifyClaimProviderRawResponseNonOpenAIProviderOmitted(t *testing.T) {
	raw := `{"error":{"message":"bad"}}`
	service := &mockClaimVerifier{err: domain.NewProviderRawResponseAppError(domain.CodeProviderUnavailable, "provider unavailable", domain.ErrProviderUnavailable, raw)}
	var logBuffer bytes.Buffer
	router := testRouterWithLogBuffer(t, service, 32768, &logBuffer)
	rec := performVerifyRequest(router, []byte(`{"provider":"other","model":"gpt","api_key":"secret","claim":"claim"}`))

	require.Equal(t, http.StatusBadGateway, rec.Code)
	var responseMap map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &responseMap))
	require.NotContains(t, responseMap, "provider_raw_response")
	require.NotContains(t, logBuffer.String(), "provider_raw_response")
	require.NotContains(t, logBuffer.String(), "message")
}

func TestVerifyClaimTimeoutOmitsProviderRawResponse(t *testing.T) {
	service := &mockClaimVerifier{err: domain.NewProviderRawResponseAppError(domain.CodeProviderTimeout, "provider call timed out", domain.ErrProviderTimeout, `{"should":"omit"}`)}
	var logBuffer bytes.Buffer
	router := testRouterWithLogBuffer(t, service, 32768, &logBuffer)
	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim"}`))

	require.Equal(t, http.StatusGatewayTimeout, rec.Code)
	var responseMap map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &responseMap))
	require.NotContains(t, responseMap, "provider_raw_response")
	require.NotContains(t, logBuffer.String(), "provider_raw_response")
	require.NotContains(t, logBuffer.String(), "should")
}

func TestVerifyClaimSuccessLogOmitsProviderRawResponse(t *testing.T) {
	confidence := 0.94
	service := &mockClaimVerifier{resp: &domain.VerifyResponse{Claim: "claim", Verdict: domain.VerdictSupported, Confidence: &confidence, Reasoning: "ok", Sources: []domain.Source{}}}
	var logBuffer bytes.Buffer
	router := testRouterWithLogBuffer(t, service, 32768, &logBuffer)
	rec := performVerifyRequest(router, []byte(`{"provider":"openai","model":"gpt","api_key":"secret","claim":"claim"}`))

	require.Equal(t, http.StatusOK, rec.Code)
	require.NotContains(t, logBuffer.String(), "provider_raw_response")
	require.NotContains(t, logBuffer.String(), "provider_request_payload")
}
