# aeo-fact-verification-api-go

Stateless internal Go microservice that verifies exactly one factual claim using a specified LLM provider and returns a normalized fact-check result.

## Architecture

Clean architecture packages:

- `cmd/server`: dependency wiring and HTTP server.
- `internal/api`: handlers, routing, request validation, response serialization, Swagger annotations.
- `internal/service`: `VerifyClaim` use case and provider invocation timeout.
- `internal/domain`: stable models, interfaces, typed errors, normalization helpers.
- `internal/provider`: provider factory, provider adapters, and provider-neutral helpers. OpenAI is implemented.
- `internal/provider/common`: shared prompt/schema helpers, canonical fact-check response parsing, redacted debug payload helpers, and raw response body capture for adapters.
- `internal/config`: environment-only configuration.

## API

- `POST /api/v1/verify`
- `GET /live`
- `GET /ready`
- `GET /health`
- `GET /swagger/index.html`

Example:

```bash
curl -X POST http://localhost:8080/api/v1/verify \
  -H 'Content-Type: application/json' \
  -d '{
    "provider":"openai",
    "model":"gpt-4o",
    "api_key":"YOUR_REQUEST_SCOPED_KEY",
    "claim":"The Eiffel Tower is in Paris."
  }'
```

Optional `language`, `country`, `max_sources`, and `temperature` controls are forwarded only when present in the request. If omitted, they are not sent to the provider and the provider's own defaults apply.

Set optional boolean `debug` to `true` to include request-scoped provider debug data (`provider_raw_response`, redacted `provider_request_payload`, and provider-call `duration_ms`) in the response and structured request log. Omit it, or set it to `false`, for the default normalized response shape.

`api_key` is request scoped only. It is not logged, persisted, cached, stored in configuration, or included in debug output. The claim is not written to stdout logs.

## Configuration

| Variable | Default |
| --- | --- |
| `PORT` | `8080` |
| `LOG_LEVEL` | `info` |
| `APP_ENV` | `local` |
| `READ_TIMEOUT` | `10s` |
| `WRITE_TIMEOUT` | `35s` |
| `PROVIDER_CALL_TIMEOUT` | `30s` |
| `MAX_REQUEST_BODY_BYTES` | `32768` |

No secrets belong in configuration.

## Running locally

```bash
make run
```

## Testing

```bash
make test
```

## Swagger

```bash
make swagger
make build
```

Swagger UI is served at `/swagger/index.html`.

## Docker

```bash
docker compose up --build
```

## Adding a provider

1. Add a new adapter in `internal/provider/<name>` implementing `domain.Verifier`.
2. Reuse `internal/provider/common` for the canonical fact-check prompt, response schema, strict response parsing/normalization, redacted debug request payload construction, and raw response body capture where applicable.
3. Keep provider-specific transport, SDK wiring, API request shape, and auth handling inside the adapter.
4. Preserve optional request-field presence at the provider boundary; do not fabricate defaults for omitted optional controls.
5. Add the provider to `Factory.NewVerifier`.
6. Add unit tests for adapter mapping/error behavior plus shared-helper coverage only when adding new shared behavior.

## Explicit non-goals

This service does not implement auth, API key storage, retries, caching, persistence, idempotency, deduplication, streaming, batch processing, fallback, gRPC, CORS, or log shipping/aggregation.
