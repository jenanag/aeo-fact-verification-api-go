package service

import (
	"context"
	"time"

	"aeo-fact-verification-api-go/internal/domain"
)

type ProviderFactory interface {
	NewVerifier(provider string) (domain.Verifier, error)
}

type ClaimVerifier struct {
	factory     ProviderFactory
	callTimeout time.Duration
}

func NewClaimVerifier(factory ProviderFactory, callTimeout time.Duration) *ClaimVerifier {
	return &ClaimVerifier{factory: factory, callTimeout: callTimeout}
}

func (s *ClaimVerifier) VerifyClaim(ctx context.Context, req domain.VerifyRequest) (*domain.VerifyResponse, error) {
	verifier, err := s.factory.NewVerifier(req.Provider)
	if err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()

	resp, err := verifier.Verify(callCtx, req)
	if err != nil {
		if callCtx.Err() == context.DeadlineExceeded {
			if domain.ErrorCode(err) == domain.CodeProviderTimeout || domain.ProviderDebugInfo(err) != nil {
				return nil, err
			}
			return nil, domain.NewAppError(domain.CodeProviderTimeout, "provider call timed out", domain.ErrProviderTimeout)
		}
		return nil, err
	}
	if resp != nil {
		resp.Verdict = domain.NormalizeVerdict(string(resp.Verdict))
		resp.Confidence = domain.ClampConfidence(resp.Confidence)
	}
	return resp, nil
}
