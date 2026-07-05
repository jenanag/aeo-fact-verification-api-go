package domain

import "context"

type Verdict string

const (
	VerdictSupported            Verdict = "supported"
	VerdictContradicted         Verdict = "contradicted"
	VerdictMixed                Verdict = "mixed"
	VerdictInsufficientEvidence Verdict = "insufficient_evidence"
	VerdictUnverifiable         Verdict = "unverifiable"
)

type VerifyRequest struct {
	Provider    string   `json:"provider" validate:"required" example:"openai"`
	Model       string   `json:"model" validate:"required" example:"gpt-4o"`
	APIKey      string   `json:"api_key" validate:"required" example:"request-scoped-provider-key"`
	Claim       string   `json:"claim" validate:"required" example:"The Eiffel Tower is in Paris."`
	Language    *string  `json:"language,omitempty" validate:"omitempty,iso639_1_basic" example:"en"`
	Country     *string  `json:"country,omitempty" validate:"omitempty,iso3166_1_alpha2_basic" example:"US"`
	MaxSources  *int     `json:"max_sources,omitempty" validate:"omitempty,gt=0" example:"5"`
	Temperature *float64 `json:"temperature,omitempty" validate:"omitempty,gte=0,lte=1" example:"0"`
	// Optional boolean. When true, includes provider debug metadata in the response and structured request log. Defaults to false; api_key is never included.
	Debug bool `json:"debug,omitempty" example:"false"`
}

type DebugInfo struct {
	// Adapter-captured raw provider HTTP/body payload before normalization, when available.
	ProviderRawResponse string `json:"provider_raw_response,omitempty"`
	// Redacted outgoing provider request payload for diagnostics. Never includes api_key; prompt claim text is redacted before logging.
	ProviderRequestPayload string `json:"provider_request_payload,omitempty"`
	// Duration of the provider call only, in milliseconds.
	DurationMS int64 `json:"duration_ms"`
}

type VerifyResponse struct {
	Claim      string   `json:"claim"`
	Verdict    Verdict  `json:"verdict"`
	Confidence *float64 `json:"confidence" extensions:"x-nullable"`
	Reasoning  string   `json:"reasoning"`
	Sources    []Source `json:"sources"`
	// Present only when debug=true was requested.
	Debug *DebugInfo `json:"debug,omitempty"`
}

type Source struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Publisher string `json:"publisher"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Legacy top-level raw provider response for selected OpenAI provider_unavailable or malformed_provider_response errors when debug is false or omitted.
	ProviderRawResponse string `json:"provider_raw_response,omitempty"`
	// Present on errors only when debug=true was requested; replaces the legacy top-level provider_raw_response shape for debug callers.
	Debug *DebugInfo `json:"debug,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrorResponse struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

// Verifier implementations must preserve optional request-field presence at the
// provider boundary: nil Language, Country, MaxSources, or Temperature means the
// caller omitted that field, so adapters must not send provider parameters or
// prompt instructions derived from it.
type Verifier interface {
	Verify(ctx context.Context, req VerifyRequest) (*VerifyResponse, error)
}
