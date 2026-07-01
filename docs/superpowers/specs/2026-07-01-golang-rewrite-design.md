# Container Factory: Go Rewrite Design

## Summary

Rewrite the existing Python pipeline tools (`generate.py`, `validate.py`, `review.py`) as a single Go binary (`cfctl`) with modular packages and full unit test coverage.

## Motivation

- Single statically-linked binary with no Python runtime dependency
- Better error messages and UX
- First-class unit testing (stdlib only)
- Idiomatic Go project structure for maintainability

## CLI Interface

Single binary `cfctl` with cobra subcommands:

```
cfctl analyze --source <path> --name <name>
cfctl generate --name <name> --source <url> --language <lang>
cfctl validate <metadata.yaml path>
cfctl render --name <name>
cfctl review --name <name> [--fail]
cfctl update-index --name <name> --version <ver>
```

Exit code 0 on success, 1 on failure. Better error messages: structured error types with usage hints.

## Project Structure

```
tools/
├── cmd/cfctl/main.go                 # cobra entry point
├── pkg/
│   ├── types/
│   │   ├── spec.go                   # Spec struct (YAML + template context)
│   │   └── registry.go               # RegistryIndex struct
│   ├── analyze/
│   │   └── analyze.go               # Language detection
│   ├── generate/
│   │   └── generate.go              # Spec generation + file creation
│   ├── validate/
│   │   └── validate.go              # Metadata policy validation
│   ├── render/
│   │   └── render.go                # Dockerfile template rendering (text/template)
│   ├── review/
│   │   └── review.go                # Dockerfile review (security, labels, healthcheck)
│   └── registry/
│       └── registry.go              # index.yaml read/write
├── go.mod
└── go.sum
```

## Shared Data Model

```go
type Spec struct {
    Name            string            `yaml:"name"`
    Version         string            `yaml:"version"`
    Description     string            `yaml:"description"`
    Source          string            `yaml:"source"`
    License         string            `yaml:"license"`
    Language        string            `yaml:"language"`
    RuntimeType     string            `yaml:"runtime_type"`
    BaseTemplate    string            `yaml:"base_template"`
    BuilderImage    string            `yaml:"builder_image"`
    RuntimeImage    string            `yaml:"runtime_image"`
    AlpineVersion   string            `yaml:"alpine_version"`
    DebianVersion   string            `yaml:"debian_version"`
    BuildCommand    string            `yaml:"build_command"`
    BinaryName      string            `yaml:"binary_name"`
    BinaryPath      string            `yaml:"binary_path"`
    BuildDeps       []string          `yaml:"build_deps"`
    RuntimePackages []string          `yaml:"runtime_packages"`
    UID             int               `yaml:"uid"`
    GID             int               `yaml:"gid"`
    AppUser         string            `yaml:"app_user"`
    Ports           []int             `yaml:"ports"`
    Volumes         []string          `yaml:"volumes"`
    Healthcheck     string            `yaml:"healthcheck"`
    ConfigDir       string            `yaml:"config_dir"`
    DefaultArgs     []string          `yaml:"default_args"`
    Env             map[string]string `yaml:"env"`
}

type RegistryIndex struct {
    Images  map[string]string `yaml:"images"`
    Updated string            `yaml:"updated"`
}
```

## Package Designs

### pkg/analyze

- Walks source directory, scores languages by config files (go.mod=10, Cargo.toml=10, etc.) and file extensions (.go=2, .rs=2, etc.)
- Returns `(language string, score int)`
- Same heuristics as Python `detect_language()`

### pkg/generate

- Generates language-specific defaults (builder image, runtime image, build deps, build command, healthcheck)
- Creates `images/<name>/metadata.yaml`
- Supports: go, rust, node, python

### pkg/validate

- Validates Spec against policy rules (name regex, base_template enum, uid>=1000, gid!=0, no runtime_packages on distroless/scratch, ports are int list)
- Collects all errors, returns `[]error` — doesn't short-circuit
- Bails on missing YAML fields with clear messages

### pkg/render

- Reads Spec from YAML
- Loads `templates/<base_template>/Dockerfile.j2`
- Converts Jinja2 syntax to Go `text/template` syntax
  - `{% %}` control flow → Go `{{ }}` actions
  - `{{ }}` expressions → `{{ }}` (identical)
  - Jinja2 filters like `| lower` → custom template funcs
- Writes `images/<name>/Dockerfile`

### pkg/review

- Reads Dockerfile, checks:
  - Security: detects root user (UID=0), package managers in runtime
  - Labels: regex check for 5 required OCI labels
  - Healthcheck: regex check for HEALTHCHECK instruction
- `--fail` flag: exit code 1 if any issue

### pkg/registry

- Read/write `registry/index.yaml`
- `UpdateIndex(name, version string) error` — adds/updates entry with timestamp

## Template Migration (Jinja2 → text/template)

The 4 existing `.j2` templates will be converted from Jinja2 syntax to Go `text/template` syntax. Key mappings:

| Jinja2 | Go text/template |
|---|---|
| `{% if cond %}...{% endif %}` | `{{if cond}}...{{end}}` |
| `{% for item in list %}...{% endfor %}` | `{{range .list}}...{{end}}` |
| `{{ var }}` | `{{ .Var }}` |
| `{{ var \| default("x") }}` | Go template func `default` |
| `{{ var \| lower }}` | `{{ .Var \| lower }}` (custom func) |

Templates remain at `templates/<base>/Dockerfile.j2` — same paths, just Go syntax.

## Testing Strategy

Package-level unit tests with stdlib `testing`:

| Package | Coverage |
|---|---|
| `pkg/analyze` | Test detection scoring against testdata/ fixture directories |
| `pkg/generate` | Test defaults for each language (go, rust, node, python) |
| `pkg/validate` | Table-driven: valid spec passes, each violation produces correct error |
| `pkg/render` | Golden file tests: render each template, verify expected strings in output |
| `pkg/review` | Test each check (security, labels, healthcheck) against known-good/bad Dockerfiles |
| `pkg/registry` | Test read/write round-trip to temp files |

All runnable: `go test ./tools/...`

## Dependencies

```
github.com/spf13/cobra   — CLI framework
gopkg.in/yaml.v3         — YAML parsing
(no test dependencies)
```

Go 1.22+. Stdlib used: `text/template`, `regexp`, `os`, `path/filepath`, `flag`, `sort`, `strings`, `fmt`, `io`, `os/exec`.

## Migrated Templates

All 4 existing Jinja2 templates under `templates/` will be converted to Go `text/template` syntax in-place. The template structure, file names, and paths remain unchanged.

## Documentation Updates

After implementation:
- `README.md` — update CLI examples to use `cfctl` instead of `python tools/*.py`
- `AGENTS.md` — update commands, gotchas, layout (tools/ is Go, not Python)
- CI workflows — update any `python tools/` references to `go run ./tools/cmd/cfctl` or prebuilt binary
