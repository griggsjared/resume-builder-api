# Resume Builder API

API-only Laravel for Go application. No frontend, sessions, or web routes:
clients authenticate with bearer tokens issued at `POST /auth/login` and
`POST /auth/register`, and every other route is under the bearer-token guard
in `apitokens/`. Routes are at the root (`/users`, `/subjects/...`,
`/auth/...`, `/healthz`) with no `/api` prefix.

## Layout

- `bootstrap/app.go` — application options, routes, middleware, database driver, migrations, seeders, commands, schedule, and services
- `routes/api.go` — all route definitions
- `handlers/` — handlers by resource (`auth`, `users`, `subjects`, and the nested subject highlights, skills, employers, educations, and their highlights); `handlers/apidata/` holds the response DTOs and the shared list/pagination shape
- `apitokens/` — bearer-token guard, token hashing, and expiry
- `services/` — domain logic (`AccessTokensService`, `UsersService`, `SubjectsService`, `SkillsService`, `EmployersService`, `EducationsService`), each with `Upsert`/`Delete` (and highlight variants on the parent services); nested-collection sync lives here, handlers stay thin
- `models/` — models and their authorization policies, one file per model
- `commands/` — console commands (`tokens:prune-expired`) and the daily schedule
- `database/migrations/`, `database/seeders/`, `database/factories/` — schema, seed data, and factories
- `tests/feature/` — HTTP feature tests and direct service tests, one file per resource

## Commands

- `go test ./...` — tests (filter by name, e.g. `go test ./tests/feature -run Subjects`)
- `go run . <command>` — app commands (`route:list`, `migrate`, `db:seed`, ...)
- `go vet ./...` and `gofmt -w .` — lint and format

## Conventions

- Read the installed framework docs via the `writing-laravel-go-apps` skill before using a framework API; don't guess.
- Match sibling files and existing patterns. Keep a model's policy in its file and factories in `database/factories/`.
- Keep handlers lean and resource-oriented (`Index`, `Show`, `Store`, `Update`, `Destroy`); use focused sub-resource packages for nested operations.
- Direct, idiomatic Go without speculative abstractions. Comments only for a non-obvious *why*.
- Tests cover app behavior: HTTP feature tests with the test client, and services tested directly. Don't test framework behavior.

## Skills

Load the relevant skill under `.agents/skills/` for the area you're working in:
`writing-laravel-go-apps`, `database-and-models`, `validation-and-input`,
`auth-and-authorization`, `queues-and-workflows`,
`testing-laravel-go-apps`, `upgrading-laravel-go`.
