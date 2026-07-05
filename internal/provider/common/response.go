package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"aeo-fact-verification-api-go/internal/domain"
)

// FactCheckResponse is the canonical provider JSON payload before it is mapped
// to the public VerifyResponse. Provider adapters that request the shared fact
// check schema can reuse this parser instead of duplicating normalization rules.
type FactCheckResponse struct {
	Verdict    string          `json:"verdict"`
	Confidence *float64        `json:"confidence"`
	Reasoning  string          `json:"reasoning"`
	Sources    []domain.Source `json:"sources"`
}

func ParseFactCheckResponse(body string, maxSources *int) (*FactCheckResponse, error) {
	decoder := json.NewDecoder(bytes.NewBufferString(body))
	decoder.DisallowUnknownFields()
	var parsed FactCheckResponse
	if err := decoder.Decode(&parsed); err != nil {
		return nil, domain.NewAppError(domain.CodeMalformedProviderResponse, "malformed provider response", domain.ErrMalformedProviderResponse)
	}
	if err := ensureEOF(decoder); err != nil {
		return nil, domain.NewAppError(domain.CodeMalformedProviderResponse, "malformed provider response", domain.ErrMalformedProviderResponse)
	}
	parsed.Verdict = string(domain.NormalizeVerdict(parsed.Verdict))
	parsed.Confidence = domain.ClampConfidence(parsed.Confidence)
	if parsed.Sources == nil {
		parsed.Sources = []domain.Source{}
	}
	if maxSources != nil && *maxSources > 0 && len(parsed.Sources) > *maxSources {
		parsed.Sources = parsed.Sources[:*maxSources]
	}
	return &parsed, nil
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("unexpected trailing data")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
