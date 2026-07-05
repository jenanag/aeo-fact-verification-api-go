# API

## POST `/api/v1/verify`

Verifies one factual claim synchronously.

### Request

```json
{
  "provider": "openai",
  "model": "gpt-4o",
  "api_key": "...",
  "claim": "The Eiffel Tower is in Paris."
}
```

Optional provider controls and opt-in debug output can be included when needed:

```json
{
  "provider": "openai",
  "model": "gpt-4o",
  "api_key": "...",
  "claim": "The Eiffel Tower is in Paris.",
  "language": "en",
  "country": "US",
  "max_sources": 5,
  "temperature": 0,
  "debug": true
}
```

### Field rules

| Field | Required | Rule |
| --- | --- | --- |
| `provider` | yes | Provider name |
| `model` | yes | Provider model |
| `api_key` | yes | Request-scoped provider API key |
| `claim` | yes | Single factual claim |
| `language` | no | Basic ISO 639-1, lowercase two letters. If omitted, not sent to the provider; the provider's own default behavior applies. |
| `country` | no | Basic ISO 3166-1 alpha-2, uppercase two letters. If omitted, not sent to the provider; the provider's own default behavior applies. |
| `max_sources` | no | Must be greater than `0` when present. If omitted, no source-count constraint is sent to the provider. |
| `temperature` | no | Range `[0,1]` when present. If omitted, not sent to the provider; the provider's own default behavior applies. |
| `debug` | no | Boolean, defaults to `false`. When `true`, includes a `debug` object in the response and provider debug fields in the structured request log. Non-boolean values are rejected with `validation_error`. |

Request bodies larger than `MAX_REQUEST_BODY_BYTES` are rejected before parsing.

`api_key` is never included in responses, debug output, or logs, regardless of `debug`. The claim is never written to stdout logs.

### Response

```json
{
  "claim": "The Eiffel Tower is in Paris.",
  "verdict": "supported",
  "confidence": 0.94,
  "reasoning": "The claim is supported by public reference sources.",
  "sources": [
    {
      "title": "Eiffel Tower",
      "url": "https://example.com/eiffel-tower",
      "publisher": "Example Publisher"
    }
  ]
}
```

With `debug: true`, successful responses include `debug`:

```json
{
  "claim": "The Eiffel Tower is in Paris.",
  "verdict": "supported",
  "confidence": 0.94,
  "reasoning": "The claim is supported by public reference sources.",
  "sources": [],
  "debug": {
    "provider_raw_response": "{...raw provider payload...}",
    "provider_request_payload": "{...redacted outgoing request payload, no api_key...}",
    "duration_ms": 842
  }
}
```

Debug fields:

| Field | Meaning |
| --- | --- |
| `provider_raw_response` | Adapter-captured raw provider HTTP/body payload before normalization, when available. This is not necessarily the canonical fact-check JSON extracted from model output. |
| `provider_request_payload` | Redacted provider request payload used for diagnosis. It never contains `api_key`; prompt claim text is redacted before logging. |
| `duration_ms` | Time spent in the provider call only. |

`confidence` is either a float in `[0.0, 1.0]` or `null`.

### Verdicts

- `supported`
- `contradicted`
- `mixed`
- `insufficient_evidence`
- `unverifiable`

Unknown provider verdicts map to `unverifiable`.

## Health endpoints

### GET `/live`

Returns `200` when the process is running.

### GET `/ready`

Returns `200` when local config and provider factory construction are valid. No provider calls are made.

### GET `/health`

Returns aggregate process health. No provider calls are made.

## Error format

```json
{
  "code": "validation_error",
  "message": "provider is required"
}
```

For OpenAI adapter errors where OpenAI returned a response body that could not be used, error responses include `provider_raw_response` with the exact raw OpenAI payload. This optional field is populated only for `malformed_provider_response` and `provider_unavailable` when `debug` is omitted or `false`.

```json
{
  "code": "malformed_provider_response",
  "message": "provider response could not be parsed",
  "provider_raw_response": "{...raw OpenAI payload...}"
}
```

When `debug: true` is also set, provider debug data is returned under the `debug` object instead of the top-level `provider_raw_response` field:

```json
{
  "code": "malformed_provider_response",
  "message": "provider response could not be parsed",
  "debug": {
    "provider_raw_response": "{...raw OpenAI payload...}",
    "provider_request_payload": "{...redacted outgoing request payload, no api_key...}",
    "duration_ms": 842
  }
}
```

For `provider_timeout` with `debug: true`, there is usually no raw response body; the response includes available debug fields such as redacted request payload and provider duration.

Validation errors may include per-field details:

```json
{
  "code": "validation_error",
  "message": "provider is required",
  "fields": [
    { "field": "provider", "message": "provider is required" }
  ]
}
```

## Error codes

| Code | HTTP |
| --- | --- |
| `validation_error` | 400 |
| `invalid_provider` | 400 |
| `provider_unavailable` | 502 |
| `provider_timeout` | 504 |
| `malformed_provider_response` | 502 |
| `internal_error` | 500 |
