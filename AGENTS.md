# Instructions for AI coding agents

Go REST API template: Gin, GORM, PostgreSQL, JWT. It is a modular monolith with Hexagonal / Clean Architecture. This is not a controller-service-repository project, so do not create `controllers/`, `services/`, or `repositories/` folders.

## Commands

```bash
make run                            # start the API
make test                           # tests without a database
make test-integration               # same tests against a temporary Postgres container, needs Docker
make fmt && make vet                # format and vet
make module name=<snake_case>       # generate a module and its migration, add table=<name> for an irregular plural
make migrate-create name=<name>     # create a migration pair
make migrate                        # apply migrations to the database in .env
```

## Where code goes

```
cmd/<name>/main.go                  entry points only, no business logic
internal/app/                       composition root: app.go builds modules, run.go builds Postgres stores
internal/modules/<module>/
  domain/                           entities, business rules, domain errors
  application/                      service.go has use cases, ports.go has the interfaces they need
  contract/                         only when other modules need this one
  adapter/http/                     handler.go, dto.go
  adapter/postgres/                 repository.go with a private record struct
  module.go                         builds the module and exposes RegisterRoutes
internal/platform/                  config, httpx, postgres, migrator, mailer, logger, password
internal/shared/fault/              errors that are safe to show to clients
internal/testkit/                   in-memory stores and Postgres helpers for tests
migrations/                         <timestamp>_<name>.up.sql and .down.sql
```

## Dependency rules

`internal/architecture_test.go` fails the build when these are broken. Fix the code, never the test.

- `domain` and `contract` import only the standard library, `github.com/google/uuid`, and `internal/shared`.
- `application` may also import its own `domain` and `contract`, and the `contract` of other modules. Never Gin, GORM, or `internal/platform`.
- `adapter` may import its own module, `internal/platform`, external libraries, and the `contract` of other modules.
- A module never imports another module except its `contract` package.
- `internal/platform` never imports a module.

## Conventions

**Errors**
- Declare expected errors in `domain/errors.go` with `fault.New("product not found")`.
- Repositories translate database errors into domain errors: `gorm.ErrRecordNotFound`, `gorm.ErrDuplicatedKey`, or zero affected rows.
- Handlers call `httpx.Fail(ctx, status, message, err)`. A `fault` error is shown with that status. Anything else becomes a 500 with a generic message and is logged, so return unexpected errors unchanged.
- Existing `auth` and `user` endpoints answer 400 for domain errors, which clients rely on. New modules use the fitting status, such as 404.

**Responses**
- Use `httpx.OK(ctx, message, data)`. The shape is `{"status", "message", "error", "data"}`, with JSON keys in `snake_case`.
- Messages follow `success create product` and `failed create product`.
- Lists use `pagination.NewPaginatedResponse`, see `internal/modules/user/adapter/http/handler.go`.
- Never return a domain entity directly. Map it to a response struct in `adapter/http`.

**Requests and access**
- Parse and validate with `httpx.Bind[RequestType](ctx)` and `binding` tags.
- Protect routes with `guard.Authenticated()`, then `guard.HasRole(...)` or `guard.SelfOrRole("id", ...)`. Read the caller with `httpx.CurrentPrincipal(ctx)`. Outside the `user` module, take role names from `internal/modules/user/contract`: `contract.RoleAdmin`, `contract.RoleUser`.

**Database**
- Always go through `postgres.Conn(ctx, r.db)`, so the query joins a transaction when there is one.
- Use cases that write more than once depend on a `Transactor` port, see `ResetPassword` in `internal/modules/auth/application/service.go`.
- Change the schema only with SQL migrations. Do not use `AutoMigrate`.
- Never build `ORDER BY` from user input without an allowlist, see `sortableColumns` in the user repository.

**Security**
- Never log or return passwords, password hashes, or tokens.
- Access, verification, and password reset tokens each have a `domain.Purpose`. Always verify a token against the purpose it was issued for.

**Style**
- Do not write code comments. Use clear names and small functions.
- Pass dependencies through constructors. No global state and no dependency injection library.
- Add new settings to `internal/platform/config/config.go` and `.env.example`.

## Skills

Read the matching file before starting one of these tasks:

| Task | File |
|---|---|
| Add a new feature or resource | `.claude/skills/create-module/SKILL.md` |
| Add an endpoint to an existing module | `.claude/skills/add-endpoint/SKILL.md` |
| Change the database schema | `.claude/skills/create-migration/SKILL.md` |
| Use data or behaviour of another module | `.claude/skills/use-another-module/SKILL.md` |
| Write or fix tests | `.claude/skills/write-tests/SKILL.md` |

## Before you finish

1. `make fmt && make vet && make test`
2. `make test-integration` when you touched a repository, a migration, or a transaction. Say so if Docker is not available.
3. Update `README.md` when a command, setting, or endpoint changed.

`make migrate`, `make migrate-rollback*`, and `make seed` act on the database configured in `.env`. Ask before running them, and never edit a migration that has already been applied.
