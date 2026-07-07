# syntax=docker/dockerfile:1

# ===========================================================================
# Stage 1 — builder
# ===========================================================================
# Compile a fully static binary so it runs on a minimal, libc-free base image.
FROM golang:1.26 AS builder

WORKDIR /src

# Download modules first so this layer stays cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

# Copy the remaining source and build.
COPY . .

# CGO disabled + GOOS=linux => a self-contained static binary. -trimpath and
# -ldflags "-s -w" strip build paths and symbol/debug tables for a smaller,
# reproducible image.
ARG VERSION=dev
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ===========================================================================
# Stage 2 — runtime (distroless, default)
# ===========================================================================
# distroless/static:nonroot ships no shell or package manager, which keeps the
# attack surface small. Because it has no shell, we cannot declare a Docker
# HEALTHCHECK here — there is no `wget`/`curl` to exec. Readiness is therefore
# polled by the orchestrator (see docker-compose.yml). If you need an in-image
# HEALTHCHECK, use the alpine runtime stage documented at the bottom instead.
FROM gcr.io/distroless/static:nonroot AS runtime

WORKDIR /app

# Copy just the compiled binary from the builder stage.
COPY --from=builder /out/api /app/api

# Run as the built-in non-root user (uid 65532) shipped by the base image.
USER nonroot:nonroot

# Document the port the HTTP server listens on (HTTP_PORT, default 8080).
EXPOSE 8080

ENTRYPOINT ["/app/api"]

# ===========================================================================
# Alternative runtime — alpine (uncomment to build with a HEALTHCHECK)
# ===========================================================================
# Alpine has a shell and wget, so it can carry a Docker HEALTHCHECK that probes
# the liveness endpoint. To use it, comment out the distroless stage above and
# uncomment the block below.
#
# FROM alpine:3.20 AS runtime
# RUN apk add --no-cache ca-certificates wget \
#     && addgroup -S app && adduser -S -G app app
# WORKDIR /app
# COPY --from=builder /out/api /app/api
# USER app
# EXPOSE 8080
# HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 \
#     CMD wget -qO- http://127.0.0.1:8080/livez || exit 1
# ENTRYPOINT ["/app/api"]
