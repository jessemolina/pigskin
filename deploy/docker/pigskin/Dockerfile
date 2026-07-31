# syntax=docker/dockerfile:1

# ---- build ----
FROM golang:1.26-alpine AS builder

WORKDIR /src

# git is needed for private module fetches.
RUN apk add --no-cache git

# Private module access. GOPRIVATE bypasses the checksum DB for mentaurolabs
# modules; git config injects the token for HTTPS clone.
ARG GITHUB_TOKEN
ENV GOPRIVATE=github.com/mentaurolabs
RUN if [ -n "$GITHUB_TOKEN" ]; then \
        git config --global url."https://x-access-token:${GITHUB_TOKEN}@github.com/".insteadOf "https://github.com/"; \
    fi

# Cache module downloads by copying go.mod/go.sum first.
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build.
COPY . .

ARG VERSION=v0.0.0-unknown
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
        -ldflags "-X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildTime=${BUILD_TIME}" \
        -o /out/pigskin ./cmd/pigskin

# ---- runtime ----
FROM alpine:3.20

# ca-certificates: outbound HTTPS to Yahoo + FantasyPros
# tzdata: log timestamps match the host TZ
# netcat: docker HEALTHCHECK below (busybox nc is present but explicit is safer)
RUN apk add --no-cache ca-certificates tzdata netcat-openbsd \
    && addgroup -S pigskin \
    && adduser -S -G pigskin pigskin

WORKDIR /app
COPY --from=builder /out/pigskin /app/pigskin
COPY --from=builder /src/migrations /app/migrations
COPY --from=builder /src/configs /app/configs

USER pigskin

# REST 8080 (admin/sync, admin/board.csv per ADR-004) + Connect 8081 (v1 API).
EXPOSE 8080 8081

# TCP readiness — both server ports must be listening. start-period covers
# migrations, Yahoo/FantasyPros client bootstrap, and any first-boot warmup.
HEALTHCHECK --interval=5s --timeout=3s --start-period=20s --retries=6 \
  CMD nc -z localhost 8080 && nc -z localhost 8081 || exit 1

ENTRYPOINT ["/app/pigskin"]
