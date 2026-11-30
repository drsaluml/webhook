# syntax=docker/dockerfile:1

# Base images can be overridden, e.g. to use a registry mirror:
#   docker build --build-arg GO_IMAGE=mirror.gcr.io/library/golang:1.27.4-alpine \
#                --build-arg RUNTIME_IMAGE=mirror.gcr.io/library/alpine:3.24 .
ARG GO_IMAGE=golang:1.27.4-alpine
ARG RUNTIME_IMAGE=alpine:3.24

# ---- build ------------------------------------------------------------------
FROM ${GO_IMAGE} AS build

WORKDIR /src

# Dependencies are vendored, so the build needs no network access.
COPY . .

ARG TARGETOS
ARG TARGETARCH
# timetzdata embeds the time zone database, so TZ works without tzdata files.
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} GOTOOLCHAIN=local \
    go build -mod=vendor -trimpath -tags timetzdata -ldflags="-s -w" -o /out/webhook .

# ---- runtime ----------------------------------------------------------------
FROM ${RUNTIME_IMAGE}

# Hooks usually run shell scripts, so keep a small shell-capable base image.
# Alpine already ships a CA bundle, so no packages are installed here.
# Add the tools your hook scripts need (git, curl, docker-cli, ...) in a
# derived image: FROM <this image> / USER root / RUN apk add --no-cache ... / USER webhook
RUN addgroup -S -g 10001 webhook \
 && adduser -S -D -H -u 10001 -G webhook -s /sbin/nologin webhook \
 && mkdir -p /etc/webhook

COPY --from=build /out/webhook /usr/local/bin/webhook

USER webhook:webhook
WORKDIR /etc/webhook
EXPOSE 9000

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:9000/ || exit 1

ENTRYPOINT ["/usr/local/bin/webhook"]
CMD ["-hooks", "/etc/webhook/hooks.json", "-verbose"]
