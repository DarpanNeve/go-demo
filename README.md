# Go Boilerplate

Production-ready Go REST API boilerplate built on [Huma](https://huma.rocks) and the standard library `net/http`.

## Features

- Huma v2 on `net/http` ServeMux: typed handlers, schema-driven validation, generated OpenAPI 3.1
- Interactive API docs at `/docs`, spec at `/openapi.json` and `/openapi.yaml`
- Clerk JWT authentication as per-operation Huma middleware
- PostgreSQL via pgx/v5, embedded Tern migrations, PG error to HTTP error mapping
- Asynq background jobs on Redis with priority queues and a welcome-email task
- Resend transactional email with HTML templates
- Zerolog structured logging with request context, New Relic APM, tracing and log forwarding
- Per-IP rate limiting, CORS, secure headers, request IDs, panic recovery
- Health endpoint reporting database and Redis status
- Environment config via koanf with validation

## Layout

```
cmd/go-boilerplate/   entry point
internal/
  config/ database/ logger/ server/
  router/ handler/ middleware/
  service/ repository/ model/
  errs/ sqlerr/ lib/{email,job}/
templates/emails/     HTML email templates
docs/llm_context.md   architecture and reusable registry
```

## Quick start

Requirements: Go 1.24+, PostgreSQL, Redis, [Task](https://taskfile.dev), [tern](https://github.com/jackc/tern).

```bash
cp .env.sample .env
task migrations:up
task run
```

API: `http://localhost:8080`, docs: `http://localhost:8080/docs`.

## Tasks

```bash
task run
task migrations:new name=<migration_name>
task migrations:up
task tidy
```

## Configuration

All variables use the `BOILERPLATE_` prefix; see `.env.sample`.

## Adding an endpoint

```go
handler.Register(api, huma.Operation{
	OperationID: "get-thing",
	Method:      http.MethodGet,
	Path:        "/api/v1/things/{id}",
	Tags:        []string{"things"},
	Security:    []map[string][]string{{middleware.BearerSecurityScheme: {}}},
	Middlewares: huma.Middlewares{middlewares.Auth.RequireAuth(api)},
}, h.Thing.Get)
```

Handlers have the signature `func(ctx context.Context, in *Input) (*Output, error)`. Returned errors pass through `handler.Register`, which maps database errors, hides internal details, logs and reports to New Relic.

## License

MIT
