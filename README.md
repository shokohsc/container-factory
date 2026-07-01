# Container Factory

LLM-assisted Docker image generation, validation, and publishing pipeline with policy enforcement.

## Pipeline

```
Upstream project → Analyze → LLM generates spec → Validate → Render → Build → Scan → Publish
```

| Step | Tool | Description |
|---|---|---|
| 1. Analyze | `generate.py analyze` | Detect language/runtime from upstream source |
| 2. Generate | `generate.py generate` | Produce structured metadata spec (via LLM or defaults) |
| 3. Validate | `validate.py` | Enforce security/standards policies on the spec |
| 4. Render | `generate.py render` | Render Dockerfile from spec + Jinja2 template |
| 5. Review | `review.py review` | Check Dockerfile for labels, HEALTHCHECK, security |
| 6. Build | CI / `docker build` | Build the image |
| 7. Scan | Hadolint + Trivy + Grype | Lint and vulnerability scan |
| 8. Publish | CI / `release.yml` | Push to GHCR, sign with Cosign, update registry |

## Quick start

```sh
# Analyze an upstream project
python tools/generate.py analyze --source /path/to/source --name my-app

# Generate the image spec
python tools/generate.py generate --name my-app --source https://github.com/org/my-app --language rust

# Validate the spec
python tools/validate.py images/my-app/metadata.yaml

# Render the Dockerfile
python tools/generate.py render --name my-app

# Review the output
python tools/review.py review --name my-app --fail
```

## Adding a new image

1. Create `images/<name>/metadata.yaml` with the required fields
2. Run `validate.py` to check policy compliance
3. Run `generate.py render` to produce the Dockerfile
4. Submit a PR — CI runs Hadolint, Trivy, and non-root verification
5. Merge to `main` to build, sign, and publish to GHCR

Or use the `workflow_dispatch` action in GitHub to auto-generate from an upstream URL.

## Project layout

```
.github/workflows/     CI pipelines (build, generate, release, security)
images/<name>/         Per-image definitions (metadata.yaml, Dockerfile, README, patches/)
templates/             Jinja2 Dockerfile templates (alpine, debian, distroless, scratch)
tools/                 Pipeline scripts (generate.py, validate.py, review.py)
policies/              Policy configs (hadolint, trivy, container standards)
prompts/               LLM system/review prompts for Dockerfile generation
registry/index.yaml    Published image version registry
```

## Base image templates

| Template | Runtime | Use case |
|---|---|---|
| `scrat-ch` | scratch | Static Go binaries, no dependencies |
| `distroless` | distroless/cc or /static | Rust, Go — minimal attack surface |
| `alpine` | alpine:3.x | Node.js, Python — native module support |
| `debian` | debian slim | Full compat, complex dependencies |

All templates enforce: non-root user, pinned versions, multi-stage builds, OCI labels, HEALTHCHECK, `--chown` on COPY.

## CI workflows

| Workflow | Trigger | What it does |
|---|---|---|
| **Build** | PR → `images/**` | Build, Hadolint (`v3.1.0`), Trivy (`v0.24.0`), non-root check, policy validation |
| **Generate** | Manual dispatch | Clone upstream, analyze, call LLM, generate spec, validate, render, open PR |
| **Release** | Push to `main` → `images/**` | Build+push to GHCR, Cosign sign, provenance+SBOM, registry index update |
| **Security** | Weekly cron + manual | Build, Dockle (`v1.3.0`), SBOM (Syft), Grype scan, Slack alert |

## Requirements

- Python 3.12+
- `pip install pyyaml jinja2`
- Docker (for local builds)
- GitHub Actions (for CI/CD pipeline)

## License

MIT
