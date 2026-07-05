package common

import (
	"fmt"
	"strings"

	"aeo-fact-verification-api-go/internal/domain"
)

const (
	ResponseSchemaName = "fact_check_result"
	RedactedClaim      = "[REDACTED_CLAIM]"
)

func SystemInstructions() string {
	return strings.Join([]string{
		"You verify exactly one factual claim.",
		"Return only JSON matching the provided schema.",
		"Use one verdict: supported, contradicted, mixed, insufficient_evidence, unverifiable.",
		"Use confidence only when there is a usable confidence signal; otherwise set it to null.",
		"Cite concise sources with title, url, and publisher when available.",
		"Do not include text outside the JSON response.",
	}, " ")
}

func BuildUserInput(req domain.VerifyRequest) string {
	var b strings.Builder
	b.WriteString("Claim to verify:\n")
	b.WriteString(req.Claim)
	b.WriteString("\n\nConstraints:\n")
	if req.MaxSources != nil {
		_, _ = fmt.Fprintf(&b, "Maximum sources: %d\n", *req.MaxSources)
	}
	if req.Language != nil {
		b.WriteString("Language: ")
		b.WriteString(*req.Language)
		b.WriteByte('\n')
	}
	if req.Country != nil {
		b.WriteString("Country: ")
		b.WriteString(*req.Country)
		b.WriteByte('\n')
	}
	return b.String()
}

func BuildRedactedUserInput(req domain.VerifyRequest) string {
	redacted := req
	redacted.Claim = RedactedClaim
	return BuildUserInput(redacted)
}

func ResponseSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"verdict", "confidence", "reasoning", "sources"},
		"properties": map[string]any{
			"verdict": map[string]any{
				"type": "string",
				"enum": []string{"supported", "contradicted", "mixed", "insufficient_evidence", "unverifiable"},
			},
			"confidence": map[string]any{"type": []string{"number", "null"}},
			"reasoning":  map[string]any{"type": "string"},
			"sources": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"title", "url", "publisher"},
					"properties": map[string]any{
						"title":     map[string]any{"type": "string"},
						"url":       map[string]any{"type": "string"},
						"publisher": map[string]any{"type": "string"},
					},
				},
			},
		},
	}
}
