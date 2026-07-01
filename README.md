# Container Factory

LLM-assisted Docker image generation, validation, and publishing pipeline with policy enforcement.

## Pipeline

```
Upstream project → Analyze → LLM generates spec → Validate → Render → Build → Scan → Publish
```

| Step | Tool | Description |
|---|---|---|
| 1. Analyze | `cfctl analyze` | Detect language/runtime from upstream source |
| 2. Generate | `cfctl generate` | Produce structured metadata spec (via LLM or defaults) |
| 3. Validate | `cfctl validate` | Enforce security/standards policies on the spec |
| 4. Render | `cfctl render` | Render Dockerfile from spec + Go template |
| 5. Review | `cfctl review` | Check Dockerfile for labels, HEALTHCHECK, security |
| 6. Build | CI / `docker build` | Build the image |
| 7. Scan | Hadolint + Grype | Lint and vulnerability scan |
| 8. Publish | CI / `release.yml` | Push to GHCR, sign with Cosign, update registry |

## Quick start

```sh
# Analyze an upstream project
cfctl analyze --source /path/to/source --name my-app

# Generate the image spec
cfctl generate --name my-app --source https://github.com/org/my-app --language rust

# Validate the spec
cfctl validate images/my-app/metadata.yaml

# Render the Dockerfile
cfctl render --name my-app

# Review the output
cfctl review --name my-app --fail
```

## Adding a new image

1. Run `cfctl generate --name <name> --source <url> --language <lang>` to create the initial spec
2. Create `images/<name>/metadata.yaml` with the required fields (or edit the generated spec)
3. Run `cfctl validate images/<name>/metadata.yaml` to check policy compliance
4. Run `cfctl render --name <name>` to produce the Dockerfile
5. Submit a PR — CI runs Hadolint, Grype, and non-root verification
6. Merge to `main` to build, sign, and publish to GHCR

Or use the `workflow_dispatch` action in GitHub to auto-generate from an upstream URL.

## Project layout

```
.github/workflows/     CI pipelines (build, generate, release, security)
images/<name>/         Per-image definitions (metadata.yaml, Dockerfile, README, patches/)
templates/             Go Dockerfile templates (alpine, debian, distroless, scratch)
tools/                 Go source code (cfctl CLI + packages)
policies/              Policy configs (hadolint, container standards)
prompts/               LLM system/review prompts for Dockerfile generation
registry/index.yaml    Published image version registry
```

## Base image templates

| Template | Runtime | Use case |
|---|---|---|
| `scratch` | scratch | Static Go binaries, no dependencies |
| `distroless` | distroless/cc or /static | Rust, Go — minimal attack surface |
| `alpine` | alpine:3.x | Node.js, Python — native module support |
| `debian` | debian slim | Full compat, complex dependencies |

All templates enforce: non-root user, pinned versions, multi-stage builds, OCI labels, HEALTHCHECK, `--chown` on COPY.

## CI workflows

| Workflow | Trigger | What it does |
|---|---|---|
| **Build** | PR → `images/**` | Build, Hadolint (`v3.3.0`), Grype scan, non-root check, `cfctl validate` |
| **Generate** | Manual dispatch | Clone upstream, analyze, generate spec, validate, render, open PR |
| **Release** | Push to `main` → `images/**` | Build+push to GHCR, Cosign sign, provenance+SBOM, registry index update |
| **Security** | Weekly cron + manual | Build, Dockle (`v0.4.15`), SBOM (Syft), Grype scan, Slack alert |
| **cfctl** | Push to `main` → `tools/**` | Build+push cfctl CLI container to GHCR |

## Requirements

- Go 1.22+
- Docker (for local builds)
- GitHub Actions (for CI/CD pipeline)

## Testing

Run all unit tests with:

```sh
go test ./tools/...
```

## License

MIT
