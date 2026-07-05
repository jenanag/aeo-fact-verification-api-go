package domain

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppError(t *testing.T) {
	base := ErrInvalidProvider
	err := NewAppError(CodeInvalidProvider, "invalid provider", base)
	require.Equal(t, "invalid provider", err.Error())
	require.True(t, errors.Is(err, base))
	require.Equal(t, CodeInvalidProvider, ErrorCode(err))

	var nilErr *AppError
	require.Empty(t, nilErr.Error())
	require.Nil(t, nilErr.Unwrap())
	require.Empty(t, ProviderRawResponse(err))

	rawErr := NewProviderRawResponseAppError(CodeProviderUnavailable, "provider unavailable", ErrProviderUnavailable, `{"error":"bad"}`)
	require.Equal(t, `{"error":"bad"}`, ProviderRawResponse(rawErr))

	debug := &DebugInfo{ProviderRawResponse: `{"raw":true}`, ProviderRequestPayload: `{"input":"[REDACTED_CLAIM]"}`, DurationMS: 3}
	debugErr := NewProviderDebugAppError(CodeProviderUnavailable, "provider unavailable", ErrProviderUnavailable, debug)
	require.Equal(t, `{"raw":true}`, ProviderRawResponse(debugErr))
	require.Same(t, debug, ProviderDebugInfo(debugErr))
	require.Nil(t, ProviderDebugInfo(errors.New("plain")))
}

func TestErrorCode(t *testing.T) {
	require.Empty(t, ErrorCode(nil))
	require.Equal(t, CodeInvalidProvider, ErrorCode(ErrInvalidProvider))
	require.Equal(t, CodeProviderUnavailable, ErrorCode(ErrProviderUnavailable))
	require.Equal(t, CodeProviderTimeout, ErrorCode(ErrProviderTimeout))
	require.Equal(t, CodeMalformedProviderResponse, ErrorCode(ErrMalformedProviderResponse))
	require.Equal(t, CodeValidationError, ErrorCode(ErrValidation))
	require.Equal(t, CodeInternalError, ErrorCode(errors.New("boom")))
}
