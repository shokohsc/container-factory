# Container Factory

LLM-assisted Docker image generation and publishing pipeline with policy enforcement.

## Commands

```sh
# Full generation pipeline (run in order):
python tools/generate.py analyze --source /tmp/upstream --name <name>
python tools/generate.py generate --name <name> --source <url> --language <lang>
python tools/validate.py images/<name>/metadata.yaml
python tools/generate.py render --name <name>
python tools/review.py review --name <name> [--fail]

# Registry:
python tools/review.py update-index --name <name> --version <ver>
```

## Gotchas

- **Template rendering uses Jinja2** (`from jinja2 import Template`), not naive `str.replace`. Templates contain `{% %}` control flow and `{{ }}` expressions that require Jinja2. The `generate.py` `cmd_render` function passes all spec keys as template context.
- **Language auto-detection** (`detect_language`) uses file/extension heuristics; it's a rough filter, not authoritative.
- **Input validation**: all `workflow_dispatch` inputs (`name`, `source`, `language`) are sanitized in `generate.yml` — name must match `^[a-zA-Z0-9_-]+$`, source must be a GitHub HTTPS URL, language must be in a known set.
- **`name` field** validated by `generate.py:validate_name()` and `validate.py` — must match `^[a-zA-Z0-9_-]+$.
- **Builder image package manager**: distroless/scratch templates detect Alpine builder images and use `apk` instead of `apt-get`.

## CI Pipelines

| Workflow | Trigger | What it does |
|---|---|---|
| `build.yml` | PR touching `images/**` | Build image, Hadolint, Trivy (`v0.24.0`), verify non-root user, `validate.py` |
| `generate.yml` | `workflow_dispatch` (manual) | Validate inputs, clone upstream, analyze, generate spec, validate, render, open PR |
| `release.yml` | Push to `main` touching `images/**` | Build+push to GHCR, Cosign sign, update `registry/index.yaml`, provenance+SBOM |
| `security.yml` | Weekly cron + manual | Build, Dockle (`v1.3.0`), SBOM (Syft `v0.17.2`), Grype scan (`v3.2.0`), Slack alert |

All workflows dynamically discover images via `find images/*/ -maxdepth 0 -type d` and build a matrix.

## Repo layout

- `images/<name>/` — image definition (metadata.yaml, Dockerfile, README.md, patches/)
- `templates/<base>/Dockerfile.j2` — base image templates (alpine, debian, distroless, scratch)
- `tools/` — Python pipeline scripts (generate.py, validate.py, review.py)
- `policies/` — hadolint.yaml, trivy.yaml, container-standards.md
- `prompts/` — LLM system/review prompts for Dockerfile generation
- `registry/index.yaml` — tracks published image versions

## Enforced standards (`validate.py` + policies)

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
- `review.py` uses regex matching for label/healthcheck checks, not substring search
- `review.py` checks `runtime_packages` against a known set of package manager names
- `release.yml` has `id: build` so Cosign receives the correct digest
