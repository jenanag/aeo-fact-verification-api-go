package api

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"aeo-fact-verification-api-go/internal/domain"
)

func strPtr(v string) *string { return &v }
func intPtr(v int) *int       { return &v }
func floatPtr(v float64) *float64 {
	return &v
}

func TestRequestValidator(t *testing.T) {
	v, err := NewRequestValidator()
	require.NoError(t, err)

	req := domain.VerifyRequest{Provider: "openai", Model: "gpt", APIKey: "key", Claim: "claim", Language: strPtr("en"), Country: strPtr("US"), MaxSources: intPtr(1), Temperature: floatPtr(0.7)}
	require.Empty(t, v.Validate(req))

	req.Language = strPtr("eng")
	req.Country = strPtr("usa")
	req.MaxSources = intPtr(-1)
	req.Temperature = floatPtr(1.1)
	fields := v.Validate(req)
	require.NotEmpty(t, fields)
}

func TestRequestValidatorSkipsNilOptionalFields(t *testing.T) {
	v, err := NewRequestValidator()
	require.NoError(t, err)

	req := domain.VerifyRequest{Provider: "openai", Model: "gpt", APIKey: "key", Claim: "claim"}
	require.Empty(t, v.Validate(req))

	req.Language = strPtr("en")
	require.Empty(t, v.Validate(req))
	req.Language = nil
	req.Country = strPtr("US")
	require.Empty(t, v.Validate(req))
	req.Country = nil
	req.MaxSources = intPtr(1)
	require.Empty(t, v.Validate(req))
	req.MaxSources = nil
	req.Temperature = floatPtr(0)
	require.Empty(t, v.Validate(req))
}

func TestRequestValidatorBoundaryValues(t *testing.T) {
	v, err := NewRequestValidator()
	require.NoError(t, err)

	valid := domain.VerifyRequest{Provider: "openai", Model: "gpt", APIKey: "key", Claim: "claim", MaxSources: intPtr(1), Temperature: floatPtr(0)}
	require.Empty(t, v.Validate(valid))

	valid.Temperature = floatPtr(1)
	require.Empty(t, v.Validate(valid))

	valid.Language = strPtr("")
	require.NotEmpty(t, v.Validate(valid))
	valid.Language = nil
	valid.Country = strPtr("")
	require.NotEmpty(t, v.Validate(valid))
	valid.Country = nil
	valid.MaxSources = intPtr(0)
	require.NotEmpty(t, v.Validate(valid))
	valid.MaxSources = intPtr(1)
	valid.Temperature = floatPtr(-0.1)
	require.NotEmpty(t, v.Validate(valid))
}

func TestOptionalFieldPresenceSurvivesJSONDecode(t *testing.T) {
	var omitted domain.VerifyRequest
	require.NoError(t, json.Unmarshal([]byte(`{"provider":"openai","model":"gpt","api_key":"key","claim":"claim"}`), &omitted))
	require.Nil(t, omitted.Language)
	require.Nil(t, omitted.Country)
	require.Nil(t, omitted.MaxSources)
	require.Nil(t, omitted.Temperature)
	require.False(t, omitted.Debug)

	var explicit domain.VerifyRequest
	require.NoError(t, json.Unmarshal([]byte(`{"provider":"openai","model":"gpt","api_key":"key","claim":"claim","language":"","country":"","max_sources":0,"temperature":0,"debug":true}`), &explicit))
	require.NotNil(t, explicit.Language)
	require.NotNil(t, explicit.Country)
	require.NotNil(t, explicit.MaxSources)
	require.NotNil(t, explicit.Temperature)
	require.Equal(t, "", *explicit.Language)
	require.Equal(t, "", *explicit.Country)
	require.Equal(t, 0, *explicit.MaxSources)
	require.Equal(t, 0.0, *explicit.Temperature)
	require.True(t, explicit.Debug)
}

func TestHTTPStatusForErrorCode(t *testing.T) {
	require.Equal(t, 400, HTTPStatusForErrorCode(domain.CodeValidationError))
	require.Equal(t, 400, HTTPStatusForErrorCode(domain.CodeInvalidProvider))
	require.Equal(t, 502, HTTPStatusForErrorCode(domain.CodeProviderUnavailable))
	require.Equal(t, 504, HTTPStatusForErrorCode(domain.CodeProviderTimeout))
	require.Equal(t, 500, HTTPStatusForErrorCode(domain.CodeInternalError))
}
