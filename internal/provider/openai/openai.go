package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"aeo-fact-verification-api-go/internal/domain"
	"aeo-fact-verification-api-go/internal/provider/common"

	openai "github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/responses"
)

type OpenAIVerifier struct {
	httpClient *http.Client
}

func NewOpenAIVerifier(httpClient *http.Client) *OpenAIVerifier {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &OpenAIVerifier{httpClient: httpClient}
}

func (v *OpenAIVerifier) Verify(ctx context.Context, req domain.VerifyRequest) (*domain.VerifyResponse, error) {
	var rawResponseBody string
	client := openai.NewClient(
		option.WithAPIKey(req.APIKey),
		option.WithHTTPClient(v.httpClient),
		option.WithMiddleware(captureRawResponseBody(&rawResponseBody)),
	)

	params := responses.ResponseNewParams{
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(common.BuildUserInput(req))},
		Instructions: openai.String(common.SystemInstructions()),
		Model:        req.Model,
		Store:        openai.Bool(false),
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigParamOfJSONSchema(common.ResponseSchemaName, common.ResponseSchema()),
		},
	}
	if req.Temperature != nil {
		params.Temperature = param.NewOpt(*req.Temperature)
	}
	debug := &domain.DebugInfo{ProviderRequestPayload: providerRequestPayload(req)}

	started := time.Now()
	result, err := client.Responses.New(ctx, params)
	debug.DurationMS = time.Since(started).Milliseconds()
	debug.ProviderRawResponse = rawResponseBody
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, domain.NewProviderDebugAppError(domain.CodeProviderTimeout, "provider call timed out", domain.ErrProviderTimeout, debug)
		}
		return nil, domain.NewProviderDebugAppError(domain.CodeProviderUnavailable, "provider unavailable", domain.ErrProviderUnavailable, debug)
	}

	parsed, err := common.ParseFactCheckResponse(result.OutputText(), req.MaxSources)
	if err != nil {
		return nil, domain.NewProviderDebugAppError(domain.CodeMalformedProviderResponse, "malformed provider response", domain.ErrMalformedProviderResponse, debug)
	}
	return &domain.VerifyResponse{
		Claim:      req.Claim,
		Verdict:    domain.NormalizeVerdict(parsed.Verdict),
		Confidence: domain.ClampConfidence(parsed.Confidence),
		Reasoning:  parsed.Reasoning,
		Sources:    parsed.Sources,
		Debug:      debug,
	}, nil
}

func providerRequestPayload(req domain.VerifyRequest) string {
	payload := map[string]any{
		"input":        common.BuildRedactedUserInput(req),
		"instructions": common.SystemInstructions(),
		"model":        req.Model,
		"store":        false,
		"text": map[string]any{
			"format": map[string]any{
				"type":   "json_schema",
				"name":   common.ResponseSchemaName,
				"schema": common.ResponseSchema(),
			},
		},
	}
	if req.Temperature != nil {
		payload["temperature"] = *req.Temperature
	}
	// api_key is used only as an Authorization header by the SDK. It is explicitly
	// excluded from this redacted debug payload and must never be added here.
	body, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(body)
}

func captureRawResponseBody(raw *string) option.Middleware {
	return func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		resp, err := next(req)
		if err != nil {
			return resp, err
		}
		return common.CaptureResponseBody(resp, raw)
	}
}
