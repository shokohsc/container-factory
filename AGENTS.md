# Container Factory

LLM-assisted Docker image generation and publishing pipeline with policy enforcement.

## Commands

```sh
# Full generation pipeline (run in order):
cfctl analyze --source /tmp/upstream --name <name>
cfctl generate --name <name> --source <url> [--language <lang>|--source-dir <path>] [--llm --llm-model <model> --llm-provider <default|homelab>]
cfctl validate images/<name>/metadata.yaml
cfctl render --name <name>
cfctl review --name <name> [--fail] [--llm --llm-model <model> --llm-provider <default|homelab>]

# Registry:
cfctl update-index --name <name> --version <ver>

# Run tests:
go test ./tools/...
```

## Gotchas

- **Language auto-detection** (`analyze.DetectLanguage`) uses file/extension heuristics; it's a rough filter, not authoritative.
- **Input validation**: all `workflow_dispatch` inputs (`name`, `source`, `language`) are sanitized in `generate.yml` — name must match `^[a-zA-Z0-9_-]+$`, source must be a GitHub HTTPS URL, language must be in a known set.
- **`name` field** validated by `validate.validateName()` and `validate.Validate()` — must match `^[a-zA-Z0-9_-]+$.
- **Builder image package manager**: distroless/scratch templates detect Alpine builder images and use `apk` instead of `apt-get`.

## CI Pipelines

| Workflow | Trigger | What it does |
|---|---|---|
| `build.yml` | PR touching `images/**` | Build image (multi-arch with QEMU), Hadolint, Grype scan (`v7.4.0`), verify non-root user, `cfctl validate` |
| `generate.yml` | `workflow_dispatch` (manual) | Validate inputs, clone upstream, analyze, generate spec (LLM or hardcoded), validate, render, open PR. `inference_target` input routes LLM calls (`default` → OpenAI-compatible, `homelab` → litellm/Ollama, `none` → hardcoded) |
| `release.yml` | Push to `main` touching `images/**` | Build+push to GHCR (`linux/amd64`, `linux/arm64`), Cosign sign, update `registry/index.yaml`, provenance+SBOM |
| `security.yml` | Weekly cron + manual | Build (multi-arch with QEMU), Dockle (`v0.4.15`), SBOM (Syft `v0.24.0`), Grype scan (`v7.4.0`), Slack alert |
| `cfctl.yml` | Push to `main` touching `tools/**` | Run unit tests, build+push cfctl CLI container (`linux/amd64`, `linux/arm64`) to GHCR |

All workflows dynamically discover images via `find images/*/ -maxdepth 0 -type d` and build a matrix.

## Repo layout

- `images/<name>/` — image definition (metadata.yaml, Dockerfile, README.md, patches/)
- `templates/<base>/Dockerfile.j2` — base image templates (alpine, debian, distroless, scratch)
- `tools/` — Go source code (cfctl CLI + packages: analyze, generate, llm, validate, render, review, registry, types)
- `policies/` — hadolint.yaml, container-standards.md
- `prompts/` — LLM system/review prompts for Dockerfile generation
- `registry/index.yaml` — tracks published image versions

## Enforced standards (`validate.Validate()` + policies)

- UID/GID must be non-root (uid >= 1000, gid != 0)
- `base_template` must be one of: alpine, debian, distroless, scratch
- Distroless/scratch images must have empty `runtime_packages`
- All base image versions must be pinned (no `:latest`)
- Multi-stage builds required; no package managers in runtime stage
- OCI labels and HEALTHCHECK required

## Security remediations applied

- CI workflow `permissions:` blocks set to least-privilege
- Third-party actions pinned to specific versions (not `@master` or major-version-only tags)
- All `COPY` instructions use `--chown=<uid>:<gid>`
- `.dockerignore` prevents build context leaks
- `review.CheckLabels()` and `review.CheckHealthcheck()` use regex matching for label/healthcheck checks, not substring search
- `review.CheckSecurity()` checks `runtime_packages` against a known set of package manager names
- `release.yml` has `id: build` so Cosign receives the correct digest
