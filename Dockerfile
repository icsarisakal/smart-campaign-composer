# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27.4
ARG NODE_VERSION=22.23.5
ARG ALPINE_VERSION=3.24

FROM node:${NODE_VERSION}-alpine${ALPINE_VERSION} AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/app .

FROM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS dev
ENV CGO_ENABLED=0
RUN go install github.com/air-verse/air@v1.67.4
COPY --chmod=755 docker/app/entrypoint.sh /usr/local/bin/docker-entrypoint
WORKDIR /app
ENTRYPOINT ["docker-entrypoint"]

FROM alpine:${ALPINE_VERSION} AS runtime
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 app \
    && adduser -S -u 10001 -G app -h /app app \
    && mkdir -p /var/lib/scc && chown app:app /var/lib/scc
COPY --chmod=755 docker/app/entrypoint.sh /usr/local/bin/docker-entrypoint
WORKDIR /app
COPY --from=build --chown=app:app /out/app ./app
COPY --from=assets --chown=app:app /src/public ./public
COPY --chown=app:app storage ./storage
USER app
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_FORMAT=json
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=5 \
    CMD wget -q -O /dev/null http://127.0.0.1:8000/up || exit 1
ENTRYPOINT ["docker-entrypoint", "./app"]
