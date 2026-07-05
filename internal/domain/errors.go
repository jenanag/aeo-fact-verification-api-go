package domain

import "errors"

const (
	CodeValidationError           = "validation_error"
	CodeInvalidProvider           = "invalid_provider"
	CodeProviderUnavailable       = "provider_unavailable"
	CodeProviderTimeout           = "provider_timeout"
	CodeMalformedProviderResponse = "malformed_provider_response"
	CodeInternalError             = "internal_error"
)

var (
	ErrValidation                = errors.New(CodeValidationError)
	ErrInvalidProvider           = errors.New(CodeInvalidProvider)
	ErrProviderUnavailable       = errors.New(CodeProviderUnavailable)
	ErrProviderTimeout           = errors.New(CodeProviderTimeout)
	ErrMalformedProviderResponse = errors.New(CodeMalformedProviderResponse)
)

type AppError struct {
	Code                string
	Message             string
	Err                 error
	ProviderRawResponse string
	Debug               *DebugInfo
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func NewAppError(code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func NewProviderRawResponseAppError(code, message string, err error, providerRawResponse string) *AppError {
	return &AppError{Code: code, Message: message, Err: err, ProviderRawResponse: providerRawResponse}
}

func NewProviderDebugAppError(code, message string, err error, debug *DebugInfo) *AppError {
	appErr := &AppError{Code: code, Message: message, Err: err, Debug: debug}
	if debug != nil {
		appErr.ProviderRawResponse = debug.ProviderRawResponse
	}
	return appErr
}

func ProviderRawResponse(err error) string {
	var appErr *AppError
	if errors.As(err, &appErr) && appErr.ProviderRawResponse != "" {
		return appErr.ProviderRawResponse
	}
	return ""
}

func ProviderDebugInfo(err error) *DebugInfo {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Debug
	}
	return nil
}

func ErrorCode(err error) string {
	if err == nil {
		return ""
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	switch {
	case errors.Is(err, ErrInvalidProvider):
		return CodeInvalidProvider
	case errors.Is(err, ErrProviderUnavailable):
		return CodeProviderUnavailable
	case errors.Is(err, ErrProviderTimeout):
		return CodeProviderTimeout
	case errors.Is(err, ErrMalformedProviderResponse):
		return CodeMalformedProviderResponse
	case errors.Is(err, ErrValidation):
		return CodeValidationError
	default:
		return CodeInternalError
	}
}
