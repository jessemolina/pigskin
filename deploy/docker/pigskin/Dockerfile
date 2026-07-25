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

RUN apk add --no-cache ca-certificates \
    && addgroup -S pigskin \
    && adduser -S -G pigskin pigskin

WORKDIR /app
COPY --from=builder /out/pigskin /app/pigskin
COPY --from=builder /src/migrations /app/migrations

USER pigskin

ENTRYPOINT ["/app/pigskin"]
