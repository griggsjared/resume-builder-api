# Resume Builder API

The Resume Builder API, implemented in Laravel for Rust. It was ported from the
original PHP/Laravel app and serves the same JSON API at the same URIs: clients
get a bearer token from `POST /auth/login` or `POST /auth/register`, then call
the resource routes under `/users` and `/subjects/...` with
`Authorization: Bearer <token>`.

## Setup

Requires Rust 1.99+ and a PostgreSQL database.

```sh
cp .env.example .env
cargo run -- key:generate
createdb resume_builder_api_rust   # or let `migrate` offer to create it
cargo run -- migrate
cargo run -- db:seed        # creates test@example.com / P@ssw0rd and prints an access token
cargo run                   # serves on http://127.0.0.1:8000
```

Point `DATABASE_URL` in `.env` at your database
(default `postgres://postgres@127.0.0.1/resume_builder_api_rust`).

## API

- `POST /auth/login` — `{email, password}` → `{access_token, expires_in, type: "bearer"}` (1 hour)
- `POST /auth/register` — `{email, password}` → same token response, role `basic`
- `GET /auth/user` — the authenticated user `{id, email, role: {value, label}}`
- `POST /auth/refresh` — exchange the current token for a new one (expiring tokens only)
- `POST /auth/logout` — revoke the current token (expiring tokens only)
- `/users`, `/subjects`, `/subjects/{subject}/highlights`, `/subjects/{subject}/skills`,
  `/subjects/{subject}/employers`, `/subjects/{subject}/educations`, and nested
  `.../employers/{employer}/highlights`, `.../educations/{education}/highlights` —
  standard `index/show/store/update/destroy` resources, all behind the bearer guard.
- `GET /healthz` → `{"status": "ok"}`

List endpoints accept `?search=`, `?order_by=`, `?order=asc|desc`, `?page=` and
`?per_page=` (default 20) and return
`{total_items, total_pages, previous_page_url, next_page_url, items}`.
`started_at`/`ended_at` are returned as `2020-01-01T00:00:00+00:00`.

## Tests

```sh
cargo test
cargo clippy --all-targets -- -D warnings
cargo fmt --check
```

Tests run against numbered copies of the database in `DATABASE_URL`
(see `src/testing.rs`), so the database user needs permission to create databases.

## Port notes

The domain logic lives in `src/services/` (`SubjectsService`, `SkillsService`,
`EmployersService`, `EducationsService`, `UsersService`, `AccessTokensService`),
mirroring the PHP services. Their nested-collection sync — passing a
collection replaces the parent's current records — is available at the service
level; the HTTP endpoints themselves still don't accept nested arrays, exactly
as the PHP validated data never included them.

Auth is deliberately hardened beyond the PHP app: login spends the same bcrypt
time whether or not the account exists (no email enumeration), failed logins
are limited to 5/minute per email+IP, `/auth/login` and `/auth/register` share
a stricter 10/minute route throttle, passwords need at least 8 characters,
changing a password revokes the user's other tokens (the current one stays
valid), and `tokens:prune-expired` (scheduled daily) deletes expired token
rows. The seeder's never-expiring token is for local development only.

Behavior follows the PHP app, including its policies (admins see everything,
basic users only their own records), the `expires_in`/`is_current` fields, and
`earned_major_degree`/`earned_minor_degree` being derived from whether a degree
name is present. Deliberate fixes while porting: foreign keys now cascade from
subjects/employers/education to their children, `subjects.last_name` and
`users.password` match what the API actually accepts (both are handled
correctly instead of failing at the database), `ended_at` is validated against
`started_at` (the PHP rule named a nonexistent field), and the unused
`subject_images` table/model — which had no routes in the PHP app — was dropped.
