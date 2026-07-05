package common

import (
	"testing"

	"github.com/stretchr/testify/require"

	"aeo-fact-verification-api-go/internal/domain"
)

func intPtr(v int) *int { return &v }

func TestParseFactCheckResponse(t *testing.T) {
	parsed, err := ParseFactCheckResponse(`{"verdict":"unknown","confidence":1.4,"reasoning":"r","sources":[{"title":"t1","url":"u1","publisher":"p1"},{"title":"t2","url":"u2","publisher":"p2"}]}`, intPtr(1))
	require.NoError(t, err)
	require.Equal(t, string(domain.VerdictUnverifiable), parsed.Verdict)
	require.Equal(t, 1.0, *parsed.Confidence)
	require.Len(t, parsed.Sources, 1)
}

func TestParseFactCheckResponseMalformed(t *testing.T) {
	_, err := ParseFactCheckResponse(`{"verdict":"supported","confidence":null,"reasoning":"r","sources":[],"extra":true}`, intPtr(5))
	require.Error(t, err)
	require.Equal(t, domain.CodeMalformedProviderResponse, domain.ErrorCode(err))
}

func TestParseFactCheckResponseNullConfidence(t *testing.T) {
	parsed, err := ParseFactCheckResponse(`{"verdict":"supported","confidence":null,"reasoning":"r","sources":[]}`, intPtr(5))
	require.NoError(t, err)
	require.Nil(t, parsed.Confidence)
}

func TestParseFactCheckResponseTrailingData(t *testing.T) {
	_, err := ParseFactCheckResponse(`{"verdict":"supported","confidence":null,"reasoning":"r","sources":[]} {}`, intPtr(5))
	require.Error(t, err)
	require.Equal(t, domain.CodeMalformedProviderResponse, domain.ErrorCode(err))
}
