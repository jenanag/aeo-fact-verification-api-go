package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeVerdict(t *testing.T) {
	require.Equal(t, VerdictSupported, NormalizeVerdict("supported"))
	require.Equal(t, VerdictContradicted, NormalizeVerdict(" CONTRADICTED "))
	require.Equal(t, VerdictUnverifiable, NormalizeVerdict("unknown"))
}

func TestNormalizeVerdictAllKnownValues(t *testing.T) {
	cases := map[string]Verdict{
		"supported":             VerdictSupported,
		"contradicted":          VerdictContradicted,
		"mixed":                 VerdictMixed,
		"insufficient_evidence": VerdictInsufficientEvidence,
		"unverifiable":          VerdictUnverifiable,
	}
	for input, expected := range cases {
		require.Equal(t, expected, NormalizeVerdict(input))
	}
}

func TestClampConfidence(t *testing.T) {
	require.Nil(t, ClampConfidence(nil))
	low := -0.2
	require.Equal(t, 0.0, *ClampConfidence(&low))
	high := 1.7
	require.Equal(t, 1.0, *ClampConfidence(&high))
	ok := 0.42
	require.Equal(t, 0.42, *ClampConfidence(&ok))
}
