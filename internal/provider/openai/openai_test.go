package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"aeo-fact-verification-api-go/internal/domain"
	"aeo-fact-verification-api-go/internal/provider/common"
)

func strPtr(v string) *string { return &v }
func intPtr(v int) *int       { return &v }
func floatPtr(v float64) *float64 {
	return &v
}

func TestOpenAIVerifierVerifySuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/responses", r.URL.Path)
		require.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		var payload map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		require.Contains(t, payload, "temperature")
		require.Equal(t, 0.0, payload["temperature"])
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"resp_1",
			"object":"response",
			"created_at":1,
			"model":"gpt-test",
			"output":[{"id":"msg_1","type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"{\"verdict\":\"supported\",\"confidence\":0.8,\"reasoning\":\"r\",\"sources\":[]}"}]}]
		}`))
	}))
	defer server.Close()
	t.Setenv("OPENAI_BASE_URL", server.URL)

	verifier := NewOpenAIVerifier(server.Client())
	resp, err := verifier.Verify(context.Background(), domain.VerifyRequest{Provider: "openai", Model: "gpt-test", APIKey: "secret", Claim: "very sensitive statement", MaxSources: intPtr(5), Temperature: floatPtr(0)})
	require.NoError(t, err)
	require.Equal(t, domain.VerdictSupported, resp.Verdict)
	require.Equal(t, 0.8, *resp.Confidence)
	require.Equal(t, "very sensitive statement", resp.Claim)
	require.NotNil(t, resp.Debug)
	require.Contains(t, resp.Debug.ProviderRawResponse, `"id":"resp_1"`)
	require.Contains(t, resp.Debug.ProviderRequestPayload, common.RedactedClaim)
	require.NotContains(t, resp.Debug.ProviderRequestPayload, "very sensitive statement")
	require.NotContains(t, resp.Debug.ProviderRequestPayload, "api_key")
	require.NotContains(t, resp.Debug.ProviderRequestPayload, "secret")
	require.GreaterOrEqual(t, resp.Debug.DurationMS, int64(0))
	require.Empty(t, domain.ProviderRawResponse(err))
}

func TestOpenAIVerifierVerifyProviderUnavailable(t *testing.T) {
	rawBody := `{"error":{"message":"bad","type":"server_error"}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(rawBody))
	}))
	defer server.Close()
	t.Setenv("OPENAI_BASE_URL", server.URL)

	verifier := NewOpenAIVerifier(server.Client())
	_, err := verifier.Verify(context.Background(), domain.VerifyRequest{Model: "gpt-test", APIKey: "secret", Claim: "claim", MaxSources: intPtr(5), Temperature: floatPtr(0)})
	require.Error(t, err)
	require.Equal(t, domain.CodeProviderUnavailable, domain.ErrorCode(err))
	require.Equal(t, rawBody, domain.ProviderRawResponse(err))
	debug := domain.ProviderDebugInfo(err)
	require.NotNil(t, debug)
	require.Equal(t, rawBody, debug.ProviderRawResponse)
	require.Contains(t, debug.ProviderRequestPayload, common.RedactedClaim)
	require.NotContains(t, debug.ProviderRequestPayload, "api_key")
	require.NotContains(t, debug.ProviderRequestPayload, "secret")
}

func TestOpenAIVerifierVerifyMalformedProviderResponseIncludesRawResponse(t *testing.T) {
	rawBody := `{
		"id":"resp_1",
		"object":"response",
		"created_at":1,
		"model":"gpt-test",
		"output":[{"id":"msg_1","type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"{\"verdict\":\"supported\",\"confidence\":null,\"reasoning\":\"r\",\"sources\":[],\"extra\":true}"}]}]
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(rawBody))
	}))
	defer server.Close()
	t.Setenv("OPENAI_BASE_URL", server.URL)

	verifier := NewOpenAIVerifier(server.Client())
	_, err := verifier.Verify(context.Background(), domain.VerifyRequest{Model: "gpt-test", APIKey: "secret", Claim: "claim", MaxSources: intPtr(5), Temperature: floatPtr(0)})
	require.Error(t, err)
	require.Equal(t, domain.CodeMalformedProviderResponse, domain.ErrorCode(err))
	require.Equal(t, rawBody, domain.ProviderRawResponse(err))
	debug := domain.ProviderDebugInfo(err)
	require.NotNil(t, debug)
	require.Equal(t, rawBody, debug.ProviderRawResponse)
	require.NotContains(t, debug.ProviderRequestPayload, "api_key")
}

func TestOpenAIVerifierVerifyProviderTimeoutOmitsRawResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(50 * time.Millisecond)
		_, _ = w.Write([]byte(`{"error":"too late"}`))
	}))
	defer server.Close()
	t.Setenv("OPENAI_BASE_URL", server.URL)

	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	verifier := NewOpenAIVerifier(server.Client())
	_, err := verifier.Verify(ctx, domain.VerifyRequest{Model: "gpt-test", APIKey: "secret", Claim: "claim", MaxSources: intPtr(5), Temperature: floatPtr(0)})
	require.Error(t, err)
	require.True(t, errors.Is(err, domain.ErrProviderTimeout))
	require.Empty(t, domain.ProviderRawResponse(err))
	debug := domain.ProviderDebugInfo(err)
	require.NotNil(t, debug)
	require.Empty(t, debug.ProviderRawResponse)
	require.NotEmpty(t, debug.ProviderRequestPayload)
	require.NotContains(t, debug.ProviderRequestPayload, "api_key")
}

func TestOpenAIProviderRequestPayloadRedactsSecrets(t *testing.T) {
	redacted := providerRequestPayload(domain.VerifyRequest{Model: "gpt-test", APIKey: "secret", Claim: "very sensitive claim", Language: strPtr("en"), Temperature: floatPtr(0)})
	require.Contains(t, redacted, common.RedactedClaim)
	require.Contains(t, redacted, common.ResponseSchemaName)
	require.NotContains(t, redacted, "very sensitive claim")
	require.NotContains(t, redacted, "api_key")
	require.NotContains(t, redacted, "secret")
}

func TestOpenAIVerifierOmittedOptionalFieldsAreNotForwarded(t *testing.T) {
	payload, resp := verifyPayloadForRequest(t, domain.VerifyRequest{Provider: "openai", Model: "gpt-test", APIKey: "secret", Claim: "claim"})
	require.NotContains(t, payload, "temperature")
	input, ok := payload["input"].(string)
	require.True(t, ok)
	require.NotContains(t, input, "Maximum sources:")
	require.NotContains(t, input, "Language:")
	require.NotContains(t, input, "Country:")
	require.Equal(t, domain.VerdictSupported, resp.Verdict)
}

func TestOpenAIVerifierExplicitOptionalFieldsAreForwarded(t *testing.T) {
	payload, _ := verifyPayloadForRequest(t, domain.VerifyRequest{Provider: "openai", Model: "gpt-test", APIKey: "secret", Claim: "claim", Language: strPtr("en"), Country: strPtr("US"), MaxSources: intPtr(2), Temperature: floatPtr(0)})
	require.Contains(t, payload, "temperature")
	require.Equal(t, 0.0, payload["temperature"])
	input := payload["input"].(string)
	require.Contains(t, input, "Maximum sources: 2")
	require.Contains(t, input, "Language: en")
	require.Contains(t, input, "Country: US")
}

func TestOpenAIVerifierMixedOptionalFieldsAreForwardedOnlyWhenPresent(t *testing.T) {
	payload, _ := verifyPayloadForRequest(t, domain.VerifyRequest{Provider: "openai", Model: "gpt-test", APIKey: "secret", Claim: "claim", Language: strPtr("en"), Temperature: floatPtr(0.3)})
	require.Contains(t, payload, "temperature")
	require.Equal(t, 0.3, payload["temperature"])
	input := payload["input"].(string)
	require.Contains(t, input, "Language: en")
	require.NotContains(t, input, "Maximum sources:")
	require.NotContains(t, input, "Country:")
}

func verifyPayloadForRequest(t *testing.T, req domain.VerifyRequest) (map[string]any, *domain.VerifyResponse) {
	t.Helper()
	var payload map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"resp_1",
			"object":"response",
			"created_at":1,
			"model":"gpt-test",
			"output":[{"id":"msg_1","type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"{\"verdict\":\"supported\",\"confidence\":0.8,\"reasoning\":\"r\",\"sources\":[{\"title\":\"t1\",\"url\":\"u1\",\"publisher\":\"p1\"},{\"title\":\"t2\",\"url\":\"u2\",\"publisher\":\"p2\"}]}"}]}]
		}`))
	}))
	defer server.Close()
	t.Setenv("OPENAI_BASE_URL", server.URL)

	resp, err := NewOpenAIVerifier(server.Client()).Verify(context.Background(), req)
	require.NoError(t, err)
	return payload, resp
}
