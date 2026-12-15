# Resume Builder API

API-only Laravel for Rust application. No frontend, sessions, or web routes:
clients authenticate with bearer tokens issued at `POST /auth/login` and
`POST /auth/register`, and every other route is under the token guard in
`src/http/guards.rs`. Routes are at the root (`/users`, `/subjects/...`,
`/auth/...`, `/healthz`) with no `/api` prefix.

## Layout

- `src/app.rs` — application configuration, migrations, auth, routing, middleware
- `src/routes/api.rs` — all route definitions
- `src/http/handlers/` — handlers by resource (`auth`, `users`, `subjects/` with nested highlights, skills, employers, educations)
- `src/http/api_data.rs` — response DTOs and the shared list/pagination shape
- `src/http/guards.rs` — bearer-token guard and token hashing/lookup
- `src/services/` — domain logic (`SubjectsService`, `SkillsService`, `EmployersService`, `EducationsService`, `UsersService`, `AccessTokensService`), each with `upsert`/`delete` (and highlight variants on the parent services); nested-collection sync lives here, handlers stay thin
- `src/models/` — models, policies, and factories, one file per model
- `src/config/`, `src/console/` — configuration structs and console commands
- `database/migrations/`, `database/seeders/` — schema and seed data
- `tests/` — HTTP feature tests, one file per resource

## Commands

- `cargo test` — tests (filter by name, e.g. `cargo test subjects`)
- `cargo run -- <command>` — app commands (`route:list`, `migrate`, `db:seed`, ...)
- `cargo clippy --all-targets -- -D warnings` and `cargo fmt` — lint and format

## Conventions

- Read the installed framework docs via the `writing-laravel-rust-apps` skill before using a framework API; don't guess.
- Match sibling files and existing patterns. Keep a model's factory and policy in its file. Group small sets of events/listeners rather than one file per type.
- Keep handlers lean and resource-oriented (`index`, `show`, `store`, `update`, `destroy`); use focused sub-resource modules for nested operations.
- Direct, idiomatic Rust without speculative abstractions. Comments only for a non-obvious *why*.
- Tests cover app behavior: HTTP feature tests with subsystem fakes, jobs/listeners/scheduled logic tested directly. Don't test framework behavior.

## Skills

Load the relevant skill under `.agents/skills/` for the area you're working in:
`writing-laravel-rust-apps`, `database-and-models`, `validation-and-input`,
`auth-and-authorization`, `queues-and-workflows`,
`testing-laravel-rust-apps`, `upgrading-laravel-rust`.
