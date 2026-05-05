# go-cms

A small, server-rendered content site and user-onboarding backend written in Go. The codebase follows a **modular monolith** layout: HTTP boundaries stay thin, domain logic lives behind service interfaces, and persistence is isolated in repositories. It is a practical foundation for a portfolio piece—clear structure, explicit seams for testing, and operational commands (migrate, seed) as first-class CLI entrypoints.

> **Note:** The Go module path is currently `github.com/AbdulrahmanMasoud/go-blog`. For GitHub and your portfolio, you may rename the repository to `go-cms` and update `go.mod` to match so imports and clone URLs stay consistent.

## What it does

- **Home** — Renders featured and “stories” article lists via HTML templates.
- **Articles** — Public detail view by ID (`GET /articles/:id`) with 404/500 error pages.
- **Users** — Registration flow with request validation (`go-playground/validator`) and password hashing.
- **Ops** — Database migrations and seeding through Cobra subcommands, sharing the same bootstrap path as the HTTP server.

## Stack

| Area | Choice |
|------|--------|
| Language | Go 1.25+ |
| HTTP | [Gin](https://github.com/gin-gonic/gin) |
| Persistence | [GORM](https://gorm.io/) + MySQL |
| Config | [Viper](https://github.com/spf13/viper) (`config/config.yml`) |
| CLI | [Cobra](https://github.com/spf13/cobra) |
| Rendering | `html/template`, static assets loaded at boot |

## Architecture

```mermaid
flowchart TB
  subgraph cmd [cmd]
    CLI[Cobra commands]
  end
  subgraph boot [pkg/bootstarp]
    Boot[Serve / Migrate / Seed]
  end
  subgraph app [internal/modules]
    HC[home]
    AC[article]
    UC[user]
  end
  subgraph infra [pkg]
    RT[routing]
    DB[database]
    CFG[config]
    HTML[html + static]
  end
  CLI --> Boot
  Boot --> CFG
  Boot --> DB
  Boot --> RT
  Boot --> HTML
  RT --> HC
  RT --> AC
  RT --> UC
  HC --> AC
  AC --> DB
  UC --> DB
```

- **`cmd/`** — Process entry and subcommands only; no business rules.
- **`internal/modules/*/`** — Feature slices: `controllers` → `services` → `repositories` → `models`, plus `routes`, `requests`, `responses`, and HTML templates where applicable.
- **`internal/providers/`** — Cross-cutting wiring (e.g. central route registration).
- **`pkg/`** — Shared, reusable infrastructure: config, DB connection, routing shell, template loading, shared error helpers.

Service and repository types are expressed behind **interfaces** in the same package, which keeps constructors simple and leaves room for fakes in tests without pulling in a heavy DI framework.

## Prerequisites

- Go **1.25.1** or compatible toolchain (as pinned in `go.mod`).
- **MySQL** reachable with credentials that match your config.
- A database created for the app (default name in sample config: `go_blog`).

## Configuration

Edit `config/config.yml`:

```yaml
app:
  name: go-blog

server:
  port: 8080
  host: localhost

db:
  host: localhost
  port: 3306
  name: go_blog
  user: root
  password: password
```

Viper loads this file at startup; adjust host, port, and credentials for your environment.

## Run locally

```bash
# Install dependencies
go mod download

# Apply schema (GORM AutoMigrate)
go run . migrate

# Optional: seed demo data
go run . seed

# Start HTTP server
go run . serve
```

Then open `http://localhost:8080` (or the host/port you configured).

### CLI commands

| Command | Purpose |
|---------|---------|
| `serve` | Load config, connect DB, register routes, serve Gin. |
| `migrate` | Run GORM migrations for `User` and `Artical` models. |
| `seed` | Populate the database (shared bootstrap with migrate). |

## HTTP routes (current)

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/` | Home: featured and stories articles. |
| `GET` | `/articles/:id` | Article detail. |
| `GET` | `/register` | Registration form (HTML). |
| `POST` | `/register` | Create user (validation + redirect). |

## Project layout

```
.
├── cmd/                    # Cobra root + serve, migrate, seed
├── config/
│   ├── config.go           # Config struct
│   └── config.yml          # Runtime settings
├── internal/
│   ├── database/           # Migration + seeder packages
│   ├── modules/
│   │   ├── artical/        # Article feature slice
│   │   ├── home/           # Home page
│   │   └── user/           # Auth / registration
│   └── providers/          # Route registration, view helpers
├── pkg/
│   ├── bootstarp/          # One-shot bootstrap for CLI + HTTP
│   ├── config/             # Viper load / getters
│   ├── database/         # Connection singleton
│   ├── errors/             # Shared HTTP/form error handling
│   ├── html/               # Template load + render
│   ├── routing/            # Gin engine + Serve()
│   └── static/             # Static file mounting
├── main.go
├── go.mod
└── go.sum
```

## Design choices (short)

1. **Feature modules under `internal/modules`** — Boundaries align with product capabilities (home, content, users) instead of a single flat `handlers` package.
2. **Interfaces at the service/repository boundary** — Swappable implementations without changing controllers; tests can stub I/O.
3. **Single bootstrap path** — `pkg/bootstarp` ensures migrate/seed/serve share config and DB setup, reducing “works on my machine” drift.
4. **Server-rendered HTML for reads** — Keeps the stack small and fits a CMS-style reading experience; JSON can be added alongside the same services if you expose an API later.

## License

Specify your license in the repository settings (for example MIT) and add a `LICENSE` file when you publish.

---

Built as a portfolio backend: structured for growth, boring in the right places (config, migrations, layered access), and easy for a reviewer to navigate in one sitting.
