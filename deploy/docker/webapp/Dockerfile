# syntax=docker/dockerfile:1
#
# pigskin webapp — Vite production build served by nginx, with the
# /pigskin.v1.* + /admin/ paths reverse-proxied to the pigskin service.
#
# Build context is the repo root (compose sets `build.context: ../..`)
# so we can COPY web/app/... directly. Node 22 is compatible with the
# workspace's engines: ">=20.11 <25" pin.

# ---- build ----
FROM node:22-alpine AS builder

RUN corepack enable && corepack prepare pnpm@10.33.2 --activate

WORKDIR /workspace

COPY web/app/package.json web/app/pnpm-lock.yaml ./web/app/

WORKDIR /workspace/web/app

RUN --mount=type=cache,id=pnpm,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile

# Full source (generated proto TS at src/gen/ is committed — no proto
# toolchain needed at image build time).
COPY web/app ./

RUN pnpm build

# ---- runtime ----
FROM nginx:1.27-alpine

# Static SPA + reverse proxy config. Backend upstream defaults to the
# compose service name; override via UPSTREAM=... at runtime if this
# image is deployed elsewhere.
ENV UPSTREAM=http://pigskin:8081
ENV REST_UPSTREAM=http://pigskin:8080

COPY deploy/docker/webapp/default.conf.template /etc/nginx/templates/default.conf.template
COPY --from=builder /workspace/web/app/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=5s --timeout=3s --start-period=5s --retries=5 \
  CMD wget -q --spider http://localhost/ || exit 1
