# Contributing

## Standards

- Keep packages small and focused.
- Use constructor-based dependency injection only.
- Do not add global mutable state or `init()` registration.
- Do not log API keys, claims, prompts, or raw provider responses.
- Keep orchestration concerns out of this service.

## Testing

Run:

```bash
make test
```

Add tests for validation, error mapping, provider parsing, verdict mapping, confidence handling, and HTTP behavior.

## Formatting

Run:

```bash
make fmt
```

## Linting

Run:

```bash
make lint
```

## Swagger

Regenerate docs before build:

```bash
make swagger
```

`make build` runs Swagger generation automatically.

## Pull requests

- Keep changes scoped.
- Include tests for behavior changes.
- Document new provider adapters in `README.md` and `Architecture.md`.
- Do not introduce persistence, caching, retries, auth, CORS, streaming, batching, or fallback unless the service requirements explicitly change.

