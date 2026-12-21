FROM golang:1.27-bookworm AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o resume-builder-api . \
    && strip resume-builder-api

FROM debian:bookworm-slim

RUN groupadd --system app \
    && useradd --system --gid app --home-dir /app app \
    && mkdir -p /app/storage/app /app/storage/logs \
    && chown -R app:app /app

WORKDIR /app
COPY --from=build /app/resume-builder-api ./resume-builder-api
COPY docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod +x ./docker-entrypoint.sh

ENV APP_BASE_PATH=/app \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

USER app
EXPOSE 8000
ENTRYPOINT ["./docker-entrypoint.sh"]
