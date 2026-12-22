FROM golang:1.24.1-alpine3.21 AS gobuilder
RUN apk add --no-cache gcc musl-dev

WORKDIR /opt/sorrel

COPY backend/go.mod backend/go.sum ./

RUN go mod download

COPY backend/ .

ENV CGO_ENABLED=1
RUN go build

FROM alpine:3.21 AS typst
ARG TYPST_VERSION=0.15.1
ARG TARGETARCH
RUN apk add --no-cache curl tar xz && \
    case "$TARGETARCH" in \
      amd64) TYPST_ARCH=x86_64 ;; \
      arm64) TYPST_ARCH=aarch64 ;; \
      *) echo "Unsupported architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac && \
    mkdir -p /tmp/typst && \
    curl -fsSL "https://github.com/typst/typst/releases/download/v${TYPST_VERSION}/typst-${TYPST_ARCH}-unknown-linux-musl.tar.xz" \
      | tar -xJ -C /tmp/typst && \
    install -m 0755 "/tmp/typst/typst-${TYPST_ARCH}-unknown-linux-musl/typst" /usr/local/bin/typst && \
    typst --version

FROM node:23.10.0-alpine3.21

RUN apk add --no-cache ca-certificates

WORKDIR /opt/sorrel/

ADD src/ src/
ADD static/ static/
COPY package.json svelte.config.js tsconfig.json vite.config.ts yarn.lock ./

RUN yarn install
RUN yarn run build

COPY --from=typst /usr/local/bin/typst /usr/local/bin/typst
COPY --from=gobuilder /opt/sorrel/backend .

CMD ["./backend"]
