ARG BUILDER_IMAGE=rust:1.77-alpine

FROM ${BUILDER_IMAGE} AS builder
ARG TARGETARCH
ARG TARGETOS
RUN apk add --no-cache \
    build-base \
    pkgconfig \
    openssl-dev

WORKDIR /app
COPY . .
RUN set -e; cargo build --release --bin atuin && cp target/release/atuin /app/atuin

FROM gcr.io/distroless/cc-debian12
ARG TARGETARCH
ARG TARGETOS
COPY --chown=65532:65532 --from=builder /app/atuin /app/atuin
ENV PORT=8888
ENV ATUIN_HOST=0.0.0.0

USER 65532:65532
EXPOSE 8888
VOLUME [ "/data" ]

ENTRYPOINT ["/app/atuin"]

LABEL org.opencontainers.image.title="atuin" \
      org.opencontainers.image.description="Magical shell history" \
      org.opencontainers.image.version="18.4" \
      org.opencontainers.image.source="https://github.com/atuinsh/atuin" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.base.name="gcr.io/distroless/cc-debian12" \
      org.opencontainers.image.ref.name="rust:1.77-alpine"