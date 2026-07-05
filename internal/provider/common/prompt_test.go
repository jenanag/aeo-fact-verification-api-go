package common

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"aeo-fact-verification-api-go/internal/domain"
)

func strPtr(v string) *string { return &v }
func floatPtr(v float64) *float64 {
	return &v
}

func TestPromptHelpers(t *testing.T) {
	instructions := SystemInstructions()
	require.Contains(t, instructions, "Return only JSON")

	input := BuildUserInput(domain.VerifyRequest{Claim: "claim", Language: strPtr("en"), Country: strPtr("US"), MaxSources: intPtr(2), Temperature: floatPtr(0)})
	require.Contains(t, input, "Maximum sources: 2")
	require.Contains(t, input, "Language: en")
	require.Contains(t, input, "Country: US")

	redacted := BuildRedactedUserInput(domain.VerifyRequest{Claim: "very sensitive claim", Language: strPtr("en")})
	require.Contains(t, redacted, RedactedClaim)
	require.NotContains(t, redacted, "very sensitive claim")

	schema := ResponseSchema()
	require.Equal(t, "object", schema["type"])
	require.Equal(t, ResponseSchemaName, "fact_check_result")
}

func TestBuildUserInputOptionalFieldsOmitted(t *testing.T) {
	input := BuildUserInput(domain.VerifyRequest{Claim: "claim"})
	require.NotContains(t, input, "Maximum sources:")
	require.NotContains(t, input, "Language:")
	require.False(t, strings.Contains(input, "Country:"))
}
