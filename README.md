# Golang Gin Clean Starter

You can join in the development (Open Source). **Let's Go!!!**

[![Go Report Card](https://goreportcard.com/badge/github.com/Caknoooo/go-gin-clean-starter)](https://goreportcard.com/report/github.com/Caknoooo/go-gin-clean-starter) [![Go Reference](https://pkg.go.dev/badge/github.com/Caknoooo/go-gin-clean-starter.svg)](https://pkg.go.dev/github.com/Caknoooo/go-gin-clean-starter) [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT) [![Release](https://img.shields.io/badge/release-v2.2.0-green.svg)](https://github.com/Caknoooo/go-gin-clean-starter/releases) <img align="right" width="200" height="200" alt="Go Gin Clean Architecture" src="https://github.com/user-attachments/assets/b7e2f353-bb6b-4ef1-88e9-6ab9bf2b8327" />

[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.26.12-blue.svg)](https://golang.org/) [![PostgreSQL](https://img.shields.io/badge/PostgreSQL-%3E%3D%2015.0-blue.svg)](https://www.postgresql.org/) [![Docker](https://img.shields.io/badge/Docker-Supported-blue.svg)](https://www.docker.com/) [![Gin](https://img.shields.io/badge/Gin-Web%20Framework-red.svg)](https://gin-gonic.com/) [![GORM](https://img.shields.io/badge/GORM-ORM-green.svg)](https://gorm.io/)

## Introduction 👋
> This template is a **modular monolith** built with **Hexagonal / Clean Architecture**. It runs as one application, but every module owns its domain, use cases, and adapters, so a module can be moved into its own service when it needs to scale separately.

## Architecture 🏛️

```
cmd/
  api/                  HTTP server
  migrate/              database migrations
  seed/                 demo data
  script/               one-off scripts
internal/
  app/                  composition root, the only place that wires everything together
  modules/
    user/
      domain/           entities and business rules
      application/      use cases and the ports they need
      contract/         what other modules may use
      adapter/          http, postgres
      module.go
    auth/               same layout
  platform/             config, http server, postgres, migrator, mailer, logger
  shared/               errors shared by every layer
  testkit/              in-memory stores and Postgres helpers for tests
migrations/             versioned SQL files
```

**Rules**, enforced by `internal/architecture_test.go`:

| Package | May depend on |
|---|---|
| `domain`, `contract` | standard library, `uuid`, `internal/shared` |
| `application` | its own `domain` and `contract`, plus the `contract` of other modules |
| `adapter` | its own module, `internal/platform`, external libraries |
| `platform` | external libraries, never a module |

**Moving a module into its own service:** other modules only know its `contract` interface. Implement that interface with an HTTP or gRPC client and swap it in `internal/app/app.go`. Two things then need redesigning, because they rely on one shared database: the transaction in the password reset flow and the foreign key from `refresh_tokens` to `users`.

**Running several instances:** the API keeps sessions in Postgres, writes logs to stdout, takes a lock while migrating, and shuts down gracefully. `/healthz` is the liveness probe and `/readyz` is the readiness probe. Outgoing email waits in an in-memory queue, so messages that are still queued are lost if the process crashes. Replace `mailer.Sender` with a message broker or an outbox table when that matters.

**Background reading:** Parnas, *On the Criteria To Be Used in Decomposing Systems into Modules* (1972); Cockburn, *Hexagonal Architecture* (2005); Martin, *Clean Architecture* (2017); Ghemawat et al., *Towards Modern Development of Cloud Applications* (HotOS 2023).

## Quick Start 🚀

### Prerequisites
- Go `>= 1.26.12`
- PostgreSQL `>= 15`, or Docker

### Installation
```bash
git clone https://github.com/Caknoooo/go-gin-clean-starter.git
cd go-gin-clean-starter
cp .env.example .env
```
Fill in `.env`. `JWT_SECRET` is required, and must be at least 32 characters when `APP_ENV=production`.

### Option 1: With Docker
```bash
make init-docker
make migrate-seed-docker
```

### Option 2: Without Docker
```bash
make migrate-seed
make run
```

The API is available at `http://localhost:8888`, or the port set in `GOLANG_PORT`.

### Production image
```bash
make build-image
```
The image contains `/api` and `/migrate`. Run `/migrate up` once per release before starting the API.

## Make Commands 🛠️

```bash
make run                                    # Run the API
make build                                  # Build every command into bin/
make test                                   # Run tests without a database
make test-integration                       # Run tests against a temporary Postgres container
make test-race                              # Run tests with the race detector
make module name=<module_name>              # Generate a module, add table=<name> for an irregular plural
make script name=example_script             # Run a script from cmd/script
```

### Migrations
```bash
make migrate                                # Run all pending migrations
make migrate-status                         # Show migration status
make migrate-rollback                       # Rollback the last batch
make migrate-rollback-batch batch=<number>  # Rollback a specific batch
make migrate-rollback-all                   # Rollback all migrations
make migrate-create name=<migration_name>   # Create a new migration
make seed                                   # Create demo accounts, refused in production
```
Every command has a `-docker` variant, for example `make migrate-docker`.

Migrations are pairs of `.up.sql` and `.down.sql` files, grouped in batches like Laravel. Each one runs in a transaction. A name such as `create_posts_table` starts with a ready-made `CREATE TABLE`.

### Creating a module
```bash
make module name=product
```
This generates a working module with a domain, use cases, HTTP and Postgres adapters, a test, and a migration. The command prints the three lines that wire it into `internal/app`.

## Endpoints 🔐

| Method | Path | Access |
|---|---|---|
| POST | `/api/auth/register`, `/login`, `/refresh` | Public |
| POST | `/api/auth/logout` | Logged in |
| POST | `/api/auth/send-verification-email`, `/verify-email` | Public |
| POST | `/api/auth/send-password-reset`, `/reset-password` | Public |
| GET | `/api/user/me` | Logged in |
| GET | `/api/user` | Admin |
| PUT, DELETE | `/api/user/:id` | Account owner or admin |

Resetting a password ends every session of that account, and each reset token works once.

## AI Coding Agents 🤖

`AGENTS.md` describes the architecture, conventions, and commands for AI tools. `CLAUDE.md` imports it for Claude Code. Step-by-step skills live in `.claude/skills`, and `.agents/skills` links to the same folder for tools that look there.

| Skill | Use it to |
|---|---|
| `create-module` | Add a new feature or resource |
| `add-endpoint` | Extend an existing module |
| `create-migration` | Change the database schema |
| `use-another-module` | Share data between modules through a contract |
| `write-tests` | Test against in-memory stores and Postgres |

## Upgrading from v2 ⬆️

- **Database:** existing databases work as they are. The migration history table and migration names are unchanged, so `make migrate` only applies what is new.
- **Commands:** `go run cmd/main.go --migrate:run` is now `go run ./cmd/migrate up`. The `make` targets keep their names.
- **Code:** packages moved under `internal/`, so custom modules have to be ported. Generate one with `make module` and move the logic over.
- **Removed:** the unused `/logs` page template, the AES and file upload helpers, and query logs written to local files.

## 📖 Documentation

### API Documentation
Explore the available endpoints and their usage in the [Postman Documentation](https://documenter.getpostman.com/view/29665461/2s9YJaZQCG). This documentation provides a comprehensive overview of the API endpoints, including request and response examples.

### Contributing
We welcome contributions! The repository includes templates for issues and pull requests to standardize contributions and improve the quality of discussions and code reviews.

- **Issue Template**: Helps in reporting bugs or suggesting features by providing a structured format
- **Pull Request Template**: Guides contributors to provide clear descriptions of changes and testing steps

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 🌟 Star History

[![Star History Chart](https://api.star-history.com/svg?repos=Caknoooo/go-gin-clean-starter&type=date&legend=top-left)](https://www.star-history.com/#Caknoooo/go-gin-clean-starter&type=date&legend=top-left)

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Gin Web Framework](https://gin-gonic.com/)
- [GORM](https://gorm.io/)
- [Go Playground Validator](https://github.com/go-playground/validator)
- [Testify](https://github.com/stretchr/testify) for testing