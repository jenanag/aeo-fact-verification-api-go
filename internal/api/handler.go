package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"aeo-fact-verification-api-go/internal/domain"
)

type ClaimVerifier interface {
	VerifyClaim(ctx context.Context, req domain.VerifyRequest) (*domain.VerifyResponse, error)
}

type Handler struct {
	service             ClaimVerifier
	validator           *RequestValidator
	logger              *slog.Logger
	maxRequestBodyBytes int64
	ready               bool
}

func NewHandler(service ClaimVerifier, validator *RequestValidator, logger *slog.Logger, maxRequestBodyBytes int64, ready bool) *Handler {
	return &Handler{service: service, validator: validator, logger: logger, maxRequestBodyBytes: maxRequestBodyBytes, ready: ready}
}

// VerifyClaim godoc
// @Summary Verify one factual claim
// @Description Verifies exactly one factual claim using the selected provider and model.
// @Tags verification
// @Accept json
// @Produce json
// @Param request body domain.VerifyRequest true "Verification request"
// @Success 200 {object} domain.VerifyResponse
// @Failure 400 {object} domain.ValidationErrorResponse
// @Failure 502 {object} domain.ErrorResponse
// @Failure 504 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /api/v1/verify [post]
func (h *Handler) VerifyClaim(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	requestID := RequestIDFromContext(r.Context())
	var req domain.VerifyRequest
	var verdict string
	var errCode string
	var providerRawResponse string
	var debugInfo *domain.DebugInfo

	defer func() {
		attrs := []any{
			"request_id", requestID,
			"provider", req.Provider,
			"model", req.Model,
			"duration_ms", time.Since(started).Milliseconds(),
		}
		if verdict != "" {
			attrs = append(attrs, "verdict", verdict)
		}
		if req.Debug && debugInfo != nil {
			if debugInfo.ProviderRawResponse != "" {
				attrs = append(attrs, "provider_raw_response", redactClaimForLog(debugInfo.ProviderRawResponse, req.Claim))
			}
			if debugInfo.ProviderRequestPayload != "" {
				attrs = append(attrs, "provider_request_payload", redactClaimForLog(debugInfo.ProviderRequestPayload, req.Claim))
			}
			attrs = append(attrs, "provider_duration_ms", debugInfo.DurationMS)
		}
		if errCode != "" {
			attrs = append(attrs, "error_type", errCode)
			if !req.Debug && providerRawResponse != "" {
				attrs = append(attrs, "provider_raw_response", redactClaimForLog(providerRawResponse, req.Claim))
			}
			h.logger.Error("verify request completed", attrs...)
			return
		}
		h.logger.Info("verify request completed", attrs...)
	}()

	r.Body = http.MaxBytesReader(w, r.Body, h.maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		errCode = domain.CodeValidationError
		writeValidationError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}
	if err := ensureSingleJSONValue(decoder); err != nil {
		errCode = domain.CodeValidationError
		writeValidationError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if fields := h.validator.Validate(req); len(fields) > 0 {
		errCode = domain.CodeValidationError
		message := fields[0].Message
		writeValidationError(w, http.StatusBadRequest, message, fields)
		return
	}

	resp, err := h.service.VerifyClaim(r.Context(), req)
	if err != nil {
		errCode = domain.ErrorCode(err)
		providerRawResponse = rawProviderResponseForError(req.Provider, errCode, err)
		debugInfo = debugInfoForError(err)
		writeAppError(w, req.Provider, err, req.Debug)
		return
	}
	verdict = string(resp.Verdict)
	if req.Debug {
		debugInfo = resp.Debug
	} else {
		resp.Debug = nil
	}
	writeJSON(w, http.StatusOK, resp)
}

// Live godoc
// @Summary Liveness check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /live [get]
func (h *Handler) Live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready godoc
// @Summary Readiness check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} domain.ErrorResponse
// @Router /ready [get]
func (h *Handler) Ready(w http.ResponseWriter, _ *http.Request) {
	if !h.ready {
		writeJSON(w, http.StatusServiceUnavailable, domain.ErrorResponse{Code: domain.CodeInternalError, Message: "service not ready"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// Health godoc
// @Summary Process health check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func ensureSingleJSONValue(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("more than one JSON value")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func writeValidationError(w http.ResponseWriter, status int, message string, fields []domain.FieldError) {
	writeJSON(w, status, domain.ValidationErrorResponse{Code: domain.CodeValidationError, Message: message, Fields: fields})
}

func writeAppError(w http.ResponseWriter, provider string, err error, debugRequested bool) {
	code := domain.ErrorCode(err)
	status := HTTPStatusForErrorCode(code)
	message := "internal error"
	var appErr *domain.AppError
	if errors.As(err, &appErr) && appErr.Message != "" {
		message = appErr.Message
	} else if code != domain.CodeInternalError {
		message = code
	}
	resp := domain.ErrorResponse{Code: code, Message: message}
	if debugRequested {
		resp.Debug = debugInfoForError(err)
	} else {
		resp.ProviderRawResponse = rawProviderResponseForError(provider, code, err)
	}
	writeJSON(w, status, resp)
}

func debugInfoForError(err error) *domain.DebugInfo {
	debug := domain.ProviderDebugInfo(err)
	if debug != nil {
		return debug
	}
	if raw := domain.ProviderRawResponse(err); raw != "" {
		return &domain.DebugInfo{ProviderRawResponse: raw}
	}
	return nil
}

func rawProviderResponseForError(provider, code string, err error) string {
	if provider != "openai" {
		return ""
	}
	switch code {
	case domain.CodeMalformedProviderResponse, domain.CodeProviderUnavailable:
		return domain.ProviderRawResponse(err)
	default:
		return ""
	}
}

func HTTPStatusForErrorCode(code string) int {
	switch code {
	case domain.CodeValidationError, domain.CodeInvalidProvider:
		return http.StatusBadRequest
	case domain.CodeProviderUnavailable, domain.CodeMalformedProviderResponse:
		return http.StatusBadGateway
	case domain.CodeProviderTimeout:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func redactClaimForLog(value, claim string) string {
	if claim == "" {
		return value
	}
	return strings.ReplaceAll(value, claim, "[REDACTED_CLAIM]")
}
