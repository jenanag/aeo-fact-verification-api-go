package provider

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"aeo-fact-verification-api-go/internal/domain"
)

func TestFactoryNewVerifier(t *testing.T) {
	factory := NewFactory(http.DefaultClient)
	verifier, err := factory.NewVerifier("openai")
	require.NoError(t, err)
	require.NotNil(t, verifier)

	_, err = factory.NewVerifier("unknown")
	require.Error(t, err)
	require.Equal(t, domain.CodeInvalidProvider, domain.ErrorCode(err))
}
