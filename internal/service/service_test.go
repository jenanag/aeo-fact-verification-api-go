package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"aeo-fact-verification-api-go/internal/domain"
)

type mockFactory struct {
	verifier domain.Verifier
	err      error
}

func (m mockFactory) NewVerifier(string) (domain.Verifier, error) {
	return m.verifier, m.err
}

type mockVerifier struct {
	resp  *domain.VerifyResponse
	err   error
	sleep time.Duration
}

func (m mockVerifier) Verify(ctx context.Context, _ domain.VerifyRequest) (*domain.VerifyResponse, error) {
	if m.sleep > 0 {
		select {
		case <-time.After(m.sleep):
		case <-ctx.Done():
			if m.err != nil {
				return nil, m.err
			}
			return nil, ctx.Err()
		}
	}
	return m.resp, m.err
}

func TestVerifyClaimNormalizesResponse(t *testing.T) {
	confidence := 2.0
	svc := NewClaimVerifier(mockFactory{verifier: mockVerifier{resp: &domain.VerifyResponse{Verdict: "weird", Confidence: &confidence}}}, time.Second)
	resp, err := svc.VerifyClaim(context.Background(), domain.VerifyRequest{Provider: "openai"})
	require.NoError(t, err)
	require.Equal(t, domain.VerdictUnverifiable, resp.Verdict)
	require.Equal(t, 1.0, *resp.Confidence)
}

func TestVerifyClaimProviderTimeout(t *testing.T) {
	svc := NewClaimVerifier(mockFactory{verifier: mockVerifier{sleep: 50 * time.Millisecond}}, time.Millisecond)
	_, err := svc.VerifyClaim(context.Background(), domain.VerifyRequest{Provider: "openai"})
	require.Error(t, err)
	require.Equal(t, domain.CodeProviderTimeout, domain.ErrorCode(err))
}

func TestVerifyClaimProviderTimeoutPreservesProviderDebugInfo(t *testing.T) {
	debugErr := domain.NewProviderDebugAppError(domain.CodeProviderTimeout, "provider call timed out", domain.ErrProviderTimeout, &domain.DebugInfo{ProviderRequestPayload: `{"input":"[REDACTED_CLAIM]"}`, DurationMS: 1})
	svc := NewClaimVerifier(mockFactory{verifier: mockVerifier{err: debugErr, sleep: 50 * time.Millisecond}}, time.Millisecond)
	_, err := svc.VerifyClaim(context.Background(), domain.VerifyRequest{Provider: "openai"})
	require.Error(t, err)
	require.Same(t, debugErr, err)
	require.NotNil(t, domain.ProviderDebugInfo(err))
}
