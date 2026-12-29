# syntax=docker/dockerfile:1.7

# ---- 1. Build the React + Three.js single-page app -------------------------
FROM node:26-alpine AS web-build
WORKDIR /src/web
RUN npm install -g pnpm@12.30.1
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

# ---- 2. Build the Go server with the SPA embedded --------------------------
FROM golang:1.27-alpine AS server-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web-build /src/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---- 3. Small runtime image -------------------------------------------------
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S app \
    && adduser -S -G app -u 10001 app
COPY --from=server-build /out/server /usr/local/bin/server
USER app
ENV ADDR=":8080"
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/health >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/server"]
