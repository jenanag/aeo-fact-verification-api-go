package provider

import (
	"aeo-fact-verification-api-go/internal/provider/openai"
	"net/http"
	"strings"

	"aeo-fact-verification-api-go/internal/domain"
)

type Factory struct {
	httpClient *http.Client
}

func NewFactory(httpClient *http.Client) *Factory {
	return &Factory{httpClient: httpClient}
}

func (f *Factory) NewVerifier(providerName string) (domain.Verifier, error) {
	switch strings.ToLower(strings.TrimSpace(providerName)) {
	case "openai":
		return openai.NewOpenAIVerifier(f.httpClient), nil
	default:
		return nil, domain.NewAppError(domain.CodeInvalidProvider, "invalid provider", domain.ErrInvalidProvider)
	}
}
