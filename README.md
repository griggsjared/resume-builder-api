# Resume Builder API

API for managing resumes: subjects with highlights, skills, employers, and
educations. Clients get a bearer token from `POST /auth/login` or
`POST /auth/register`, then call the resource routes with
`Authorization: Bearer <token>`.

## Setup

Requires Rust and PostgreSQL.

```sh
cp .env.example .env
cargo run -- key:generate
createdb resume_builder_api
cargo run -- migrate
cargo run -- db:seed   # creates test@example.com / P@ssw0rd and prints an access token
cargo run              # serves on http://127.0.0.1:8000
```

## Docker

```sh
docker compose up -d --build   # app on http://127.0.0.1:8000, plus Postgres and the scheduler
```

The image runs migrations on boot and serves on `$PORT` (default 8000). On
Railway, set `APP_KEY`, `APP_ENV=production`, `APP_DEBUG=false`, `APP_URL`,
and `DATABASE_URL` as variables, and add a second service from the same image
with start command `/app/resume-builder-api schedule:work` for the daily
token prune.

## API

- `POST /auth/login` — `{email, password}` → `{access_token, expires_in, type: "bearer"}` (1 hour)
- `POST /auth/register` — same token response; creates a `basic` user
- `GET /auth/user` — the authenticated user `{id, email, role: {value, label}}`
- `POST /auth/refresh` / `POST /auth/logout` — exchange or revoke the current token
- `/users`, `/subjects`, `/subjects/{subject}/highlights`,
  `/subjects/{subject}/skills`, `/subjects/{subject}/employers`,
  `/subjects/{subject}/educations`, and nested
  `.../employers/{employer}/highlights`, `.../educations/{education}/highlights` —
  `index/show/store/update/destroy` resources behind the bearer guard
- `GET /healthz` → `{"status": "ok"}`

Admins see and manage everything; basic users only see and manage their own
records. List endpoints accept `?search=`, `?order_by=`, `?order=asc|desc`,
`?page=` and `?per_page=` (default 20) and return
`{total_items, total_pages, previous_page_url, next_page_url, items}`.

Passwords need at least 8 characters. Changing a password revokes the user's
other tokens. `cargo run -- tokens:prune-expired` deletes expired tokens
(it is scheduled daily).

## Tests

```sh
cargo test
cargo clippy --all-targets -- -D warnings
cargo fmt --check
```
