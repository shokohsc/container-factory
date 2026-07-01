# Container Standards

## Security Requirements

1. **Non-root user**: All images MUST run as a non-root user (UID != 0)
2. **Read-only rootfs**: Images SHOULD be compatible with read-only root filesystem
3. **Dropped capabilities**: Containers SHOULD NOT require elevated capabilities
4. **Minimal packages**: Runtime images MUST NOT contain package managers
5. **Pinned versions**: Base image versions MUST be pinned (no `:latest`)
6. **No curl|sh**: MUST NOT pipe curl output to shell
7. **No SSH**: MUST NOT include SSH server or client
8. **Immutable entrypoint**: Entrypoint MUST NOT be overridable at runtime
9. **Init process**: SHOULD use tini or dumb-init for signal handling

## Build Standards

1. **Multi-stage builds**: MUST use multi-stage builds to minimize runtime image
2. **Layer ordering**: Optimize layer ordering for cache efficiency
3. **BuildKit cache**: MUST use `--mount=type=cache` for build dependencies
4. **OCI labels**: MUST include standard OCI labels
5. **SBOM**: MUST generate SBOM on release builds
6. **Provenance**: MUST generate provenance attestations on release

## Runtime Standards

1. **HEALTHCHECK**: MUST include HEALTHCHECK instruction
2. **Signal handling**: MUST handle SIGTERM/SIGINT gracefully
3. **Configurable UID/GID**: SHOULD support `PUID`/`PGID` env vars
4. **Documented env vars**: All environment variables MUST be documented
5. **Volume ownership**: VOLUME permissions MUST be fixed at build time

## Base Image Recommendations

| Language | Runtime | Builder |
|----------|---------|---------|
| Go | distroless/static, scratch | golang:alpine |
| Rust | distroless/cc, debian:slim | rust:alpine |
| Node.js | distroless/nodejs | node:alpine |
| Python | python:slim | python:alpine (with uv) |
