package domain

import "strings"

func NormalizeVerdict(value string) Verdict {
	switch Verdict(strings.ToLower(strings.TrimSpace(value))) {
	case VerdictSupported:
		return VerdictSupported
	case VerdictContradicted:
		return VerdictContradicted
	case VerdictMixed:
		return VerdictMixed
	case VerdictInsufficientEvidence:
		return VerdictInsufficientEvidence
	case VerdictUnverifiable:
		return VerdictUnverifiable
	default:
		return VerdictUnverifiable
	}
}

func ClampConfidence(value *float64) *float64 {
	if value == nil {
		return nil
	}
	clamped := *value
	if clamped < 0 {
		clamped = 0
	}
	if clamped > 1 {
		clamped = 1
	}
	return &clamped
}
