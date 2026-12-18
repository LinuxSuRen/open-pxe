# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:24-bookworm-slim AS web
WORKDIR /src/web
RUN npm install -g pnpm@12.29.0
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
# web/public/logo.svg is a symlink to ../../docs/logo.svg in the repository.
# The Docker web stage only copies web/, so bring the logo target in as well.
COPY docs/logo.svg /src/docs/logo.svg
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS build
ARG TARGETOS=linux
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=web /src/web/dist ./internal/webui/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/open-pxe ./cmd/open-pxe

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/open-pxe /usr/local/bin/open-pxe
VOLUME ["/var/lib/open-pxe"]
ENV OPEN_PXE_ADDR=:8088 \
    OPEN_PXE_DATA_DIR=/var/lib/open-pxe \
    OPEN_PXE_OPEN_BROWSER=off
EXPOSE 8088 67/udp 69/udp 4011/udp
ENTRYPOINT ["/usr/local/bin/open-pxe"]
