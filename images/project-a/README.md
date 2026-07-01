# atuin

Magical shell history

**Source:** https://github.com/atuinsh/atuin
**Version:** 18.4
**Base:** gcr.io/distroless/cc-debian12

## Usage

```bash
docker run -d \
  --name atuin \
  -p 8888:8888 \
  -v atuin-data:/data \
  ghcr.io/yourname/atuin:18.4
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 8888 | HTTP server port |
| ATUIN_HOST | 0.0.0.0 | Bind address |

## Volumes

- `/data` - Atuin data directory

## Security

- Runs as non-root user (UID 65532)
- Read-only root filesystem compatible
- Based on distroless/cc for minimal attack surface
