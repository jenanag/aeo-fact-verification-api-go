# Architecture

## Clean architecture

Dependencies point inward:

`cmd/server -> api -> service -> domain`

`cmd/server -> provider -> domain`

The service layer depends on a provider factory interface. Provider adapters depend on domain models and expose provider debug metadata through shared domain response/error fields. Provider-neutral helper code lives in `internal/provider/common`; adapters reuse it for the canonical fact-check prompt, JSON schema, strict response parsing/normalization, redacted debug payload components, and raw body capture where applicable. The handler only surfaces debug metadata when the caller sets `debug: true`, except for the legacy OpenAI error-only top-level raw-response behavior described below.

## Request lifecycle

1. Chi routes the request.
2. Request ID and recovery middleware run.
3. Handler applies request body size limit before JSON parsing.
4. Handler validates fields without fabricating defaults for optional provider controls.
5. Service selects the provider through constructor-injected factory.
6. Service wraps the single provider call with `PROVIDER_CALL_TIMEOUT`.
7. The adapter builds its provider-specific request using shared prompt/schema helpers where applicable, performs the provider-specific outbound call, captures raw response body/debug metadata, parses canonical fact-check JSON through shared parsing helpers, and maps the result to a domain response.
8. Handler returns normalized JSON. It includes `debug` only when requested and logs request metadata only, plus provider debug attributes only when requested.

Optional `language`, `country`, `max_sources`, and `temperature` values are preserved as present-or-absent from JSON decoding through the provider boundary. When one of these fields is omitted, no default value is created on the caller's behalf and no provider parameter or prompt instruction is derived from it.

The claim and API key are never written to stdout logs. The API key is never included in response or debug fields. Provider request payload debug data is explicitly redacted before it can be surfaced or logged: `api_key` is omitted and prompt claim text is replaced with `[REDACTED_CLAIM]`.

OpenAI has one legacy scoped error-only exception to the raw-output rule: when OpenAI returns a body that results in `malformed_provider_response` or a non-2xx body that results in `provider_unavailable`, the adapter attaches the exact raw OpenAI response to the typed error. If `debug` is omitted or `false`, the API includes it as top-level `provider_raw_response`, and the request error log includes the same value. This does not apply to success, validation errors, timeouts without a body, internal errors, or any non-OpenAI provider.

The optional `debug` request flag is a controlled, caller opt-in exception for provider diagnostics. When `debug: true`, the API response includes a `debug` object and the structured request log includes the same provider diagnostics. This folds the legacy error-path raw response into `debug.provider_raw_response` for consistent debug shape; when `debug` is not set, the legacy top-level error field remains unchanged. Successful non-debug responses remain normalized-only.

The OpenAI adapter captures all three debug fields cleanly: raw response body, redacted outgoing request payload, and provider-call duration. Raw response body capture uses the provider-neutral `internal/provider/common` helper through OpenAI SDK middleware. For `provider_timeout`, there is usually no raw response body because no provider body was received before cancellation; the debug object still includes the redacted request payload and duration when available.

## Provider flow

| Step | Owner |
| --- | --- |
| Provider selection | Orchestrator request + local factory |
| Canonical prompt/input construction | `internal/provider/common`, adapted by provider adapter |
| Provider request shape and SDK/client call | Provider adapter |
| Timeout | Service layer context |
| Retry/fallback | Not implemented |
| Raw response body capture | Shared helper installed by provider adapter when supported |
| Canonical fact-check JSON parsing | `internal/provider/common` |
| Debug metadata assembly | Provider adapter, surfaced by handler only when requested |
| Normalization | Provider/domain shared helpers |

## Verdict mapping

| Provider value | Normalized verdict |
| --- | --- |
| `supported` | `supported` |
| `contradicted` | `contradicted` |
| `mixed` | `mixed` |
| `insufficient_evidence` | `insufficient_evidence` |
| `unverifiable` | `unverifiable` |
| anything else | `unverifiable` |

## Dependency graph

- `cmd/server` wires config, logger, HTTP client, provider factory, service, handler, router.
- `internal/api` depends on `domain` and handler interface.
- `internal/service` depends on `domain` and a provider factory interface.
- `internal/provider` owns the factory and adapter packages.
- `internal/provider/common` depends on `domain` and the standard library only.
- `internal/provider/openai` depends on `domain`, `internal/provider/common`, and the OpenAI SDK.
- `internal/domain` has no provider-specific logic.
- `internal/config` reads environment only.
