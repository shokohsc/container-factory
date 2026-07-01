# Container Factory Go Rewrite Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rewrite Python pipeline tools (generate.py, validate.py, review.py) as a single Go binary `cfctl` with cobra, add unit tests, and update documentation.

**Architecture:** Single Go module (`tools/`) with shared `pkg/types` for the Spec data model, separate packages per concern (analyze, generate, validate, render, review, registry), and a `cmd/cfctl/main.go` cobra entry point. Templates keep their current paths but use Go `text/template` syntax.

**Tech Stack:** Go 1.22+, cobra, gopkg.in/yaml.v3, stdlib testing, Go text/template

## Global Constraints

- Go 1.22+ minimum version
- CLI interface matches existing Python tools exactly (same subcommands, flags) but with better error messages
- No third-party test dependencies (stdlib `testing` only)
- Single binary `cfctl` with cobra subcommands
- `gopkg.in/yaml.v3` for YAML parsing
- All unit tests pass: `go test ./tools/...`
- Templates remain at `templates/<base>/Dockerfile.j2` with Go `text/template` syntax

---

### Task 1: Go Module + Shared Types

**Files:**
- Create: `tools/go.mod`
- Create: `tools/pkg/types/spec.go`
- Create: `tools/pkg/types/registry.go`

**Interfaces:**
- Produces: `types.Spec` — used by all subsequent packages
- Produces: `types.RegistryIndex` — used by registry package

- [ ] **Step 1: Initialize Go module**

```bash
cd /workspace/tools && go mod init github.com/container-factory/tools
```

- [ ] **Step 2: Add dependencies**

```bash
cd /workspace/tools && go get github.com/spf13/cobra@latest && go get gopkg.in/yaml.v3@latest
```

- [ ] **Step 3: Create `pkg/types/spec.go`**

```go
package types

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
```

- [ ] **Step 4: Create `pkg/types/registry.go`**

```go
package types

type RegistryEntry struct {
	Version string `yaml:"version"`
	Updated string `yaml:"updated"`
}

type RegistryIndex struct {
	Images  map[string]RegistryEntry `yaml:"images"`
	Updated string                   `yaml:"updated"`
}
```

- [ ] **Step 5: Verify module compiles**

```bash
cd /workspace/tools && go build ./pkg/types/
```

Expected: no output (success).

- [ ] **Step 6: Commit**

```bash
cd /workspace && git add tools/go.mod tools/go.sum tools/pkg/types/
git commit -m "feat: add Go module and shared types"
```

---

### Task 2: Analyze Package + Tests

**Files:**
- Create: `tools/pkg/analyze/analyze.go`
- Create: `tools/pkg/analyze/analyze_test.go`
- Create: `tools/pkg/analyze/testdata/go/go.mod` (empty fixture)
- Create: `tools/pkg/analyze/testdata/rust/Cargo.toml` (empty fixture)
- Create: `tools/pkg/analyze/testdata/python/pyproject.toml` (empty fixture)

**Interfaces:**
- Consumes: none (pure function)
- Produces: `func DetectLanguage(sourceDir string) (string, int)` — returns language name and confidence score

- [ ] **Step 1: Write the failing test**

```go
// analyze_test.go
package analyze

import (
	"path/filepath"
	"testing"
)

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		name     string
		dir      string
		wantLang string
	}{
		{
			name:     "go project",
			dir:      "testdata/go",
			wantLang: "go",
		},
		{
			name:     "rust project",
			dir:      "testdata/rust",
			wantLang: "rust",
		},
		{
			name:     "python project",
			dir:      "testdata/python",
			wantLang: "python",
		},
		{
			name:     "unknown project",
			dir:      "testdata/empty",
			wantLang: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			absDir, _ := filepath.Abs(tt.dir)
			got, _ := DetectLanguage(absDir)
			if got != tt.wantLang {
				t.Errorf("DetectLanguage(%q) = %q, want %q", tt.dir, got, tt.wantLang)
			}
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /workspace/tools && go test ./pkg/analyze/ -v 2>&1 || true
```

Expected: compilation error (package not found).

- [ ] **Step 3: Create test fixture directories**

```bash
mkdir -p /workspace/tools/pkg/analyze/testdata/go \
  /workspace/tools/pkg/analyze/testdata/rust \
  /workspace/tools/pkg/analyze/testdata/python \
  /workspace/tools/pkg/analyze/testdata/empty

touch /workspace/tools/pkg/analyze/testdata/go/go.mod
touch /workspace/tools/pkg/analyze/testdata/rust/Cargo.toml
touch /workspace/tools/pkg/analyze/testdata/python/pyproject.toml
```

- [ ] **Step 4: Write implementation**

```go
// analyze.go
package analyze

import (
	"os"
	"path/filepath"
	"strings"
)

func DetectLanguage(sourceDir string) (string, int) {
	files := make(map[string]bool)
	extensions := make(map[string]bool)

	filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
			return filepath.SkipDir
		}
		if !info.IsDir() {
			base := info.Name()
			files[base] = true
			if idx := strings.LastIndex(base, "."); idx >= 0 {
				extensions[base[idx:]] = true
			}
		}
		return nil
	})

	score := make(map[string]int)

	if files["Cargo.toml"] {
		score["rust"] = 10
	}
	if files["go.mod"] || files["go.sum"] {
		score["go"] = 10
	}
	if files["package.json"] {
		score["node"] = 10
	}
	if files["pyproject.toml"] || files["setup.py"] || files["requirements.txt"] {
		score["python"] = 10
	}
	if files["Makefile"] || files["CMakeLists.txt"] {
		score["c"] += 3
	}
	if files["pom.xml"] || files["build.gradle"] {
		score["java"] = 10
	}
	if files["Gemfile"] {
		score["ruby"] = 10
	}

	extScores := map[string]string{
		".rs":   "rust",
		".go":   "go",
		".ts":   "node",
		".js":   "node",
		".py":   "python",
		".c":    "c",
		".cpp":  "c",
		".java": "java",
		".rb":   "ruby",
	}

	for ext, lang := range extScores {
		if extensions[ext] {
			if _, ok := score[lang]; !ok {
				score[lang] = 0
			}
			score[lang] += 2
		}
	}

	if len(score) == 0 {
		return "unknown", 0
	}

	bestLang := ""
	bestScore := 0
	for lang, s := range score {
		if s > bestScore {
			bestScore = s
			bestLang = lang
		}
	}
	return bestLang, bestScore
}
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd /workspace/tools && go test ./pkg/analyze/ -v
```

Expected: all 4 tests PASS.

- [ ] **Step 6: Run test for unknown dir to verify edge case**

Add test case to `analyze_test.go`:
```go
{
    name:     "unknown project",
    dir:      "testdata/empty",
    wantLang: "unknown",
},
```

- [ ] **Step 7: Commit**

```bash
cd /workspace && git add tools/pkg/analyze/ && git commit -m "feat: add language detection (analyze package)"
```

---

### Task 3: Generate Package + Tests

**Files:**
- Create: `tools/pkg/generate/generate.go`
- Create: `tools/pkg/generate/generate_test.go`

**Interfaces:**
- Consumes: `types.Spec`
- Produces: `func Generate(name, source, language string) (*types.Spec, error)` — returns populated Spec with language-specific defaults
- Produces: `func WriteSpec(spec *types.Spec, path string) error` — writes YAML to disk

- [ ] **Step 1: Write the failing test**

```go
// generate_test.go
package generate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateDefaults(t *testing.T) {
	tests := []struct {
		name               string
		language           string
		wantBuilderImage   string
		wantRuntimeImage   string
		wantBaseTemplate   string
	}{
		{
			name:             "go",
			language:         "go",
			wantBuilderImage: "golang:1.23-alpine",
			wantRuntimeImage: "gcr.io/distroless/static-debian12",
			wantBaseTemplate: "distroless",
		},
		{
			name:             "rust",
			language:         "rust",
			wantBuilderImage: "rust:1.77-alpine",
			wantRuntimeImage: "gcr.io/distroless/cc-debian12",
			wantBaseTemplate: "distroless",
		},
		{
			name:             "node",
			language:         "node",
			wantBuilderImage: "node:22-alpine",
			wantRuntimeImage: "",
			wantBaseTemplate: "alpine",
		},
		{
			name:             "python",
			language:         "python",
			wantBuilderImage: "python:3.12-alpine",
			wantRuntimeImage: "",
			wantBaseTemplate: "alpine",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec, err := Generate("test-app", "https://github.com/org/test-app", tt.language)
			if err != nil {
				t.Fatalf("Generate() error = %v", err)
			}
			if spec.BuilderImage != tt.wantBuilderImage {
				t.Errorf("BuilderImage = %q, want %q", spec.BuilderImage, tt.wantBuilderImage)
			}
			if spec.RuntimeImage != tt.wantRuntimeImage {
				t.Errorf("RuntimeImage = %q, want %q", spec.RuntimeImage, tt.wantRuntimeImage)
			}
			if spec.BaseTemplate != tt.wantBaseTemplate {
				t.Errorf("BaseTemplate = %q, want %q", spec.BaseTemplate, tt.wantBaseTemplate)
			}
		})
	}
}

func TestWriteSpec(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metadata.yaml")

	spec := &types.Spec{
		Name:     "test-app",
		Language: "go",
		Version:  "1.0.0",
	}

	err := WriteSpec(spec, path)
	if err != nil {
		t.Fatalf("WriteSpec() error = %v", err)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("WriteSpec() did not create file")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if len(data) == 0 {
		t.Errorf("WriteSpec() wrote empty file")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /workspace/tools && go test ./pkg/generate/ -v 2>&1 || true
```

Expected: compilation errors.

- [ ] **Step 3: Write implementation**

```go
// generate.go
package generate

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/container-factory/tools/pkg/types"
	"gopkg.in/yaml.v3"
)

func Generate(name, source, language string) (*types.Spec, error) {
	spec := &types.Spec{
		Name:            name,
		Version:         "latest",
		Description:     fmt.Sprintf("%s container image", name),
		Source:          source,
		License:         "MIT",
		Language:        language,
		RuntimeType:     "binary",
		BaseTemplate:    "distroless",
		BuilderImage:    "golang:1.23-alpine",
		RuntimeImage:    "gcr.io/distroless/static-debian12",
		AlpineVersion:   "3.20",
		DebianVersion:   "bookworm",
		BuildCommand:    "",
		BinaryName:      name,
		BinaryPath:      fmt.Sprintf("/app/%s", name),
		BuildDeps:       []string{},
		RuntimePackages: []string{},
		UID:             65532,
		GID:             65532,
		AppUser:         "app",
		Ports:           []int{},
		Volumes:         []string{},
		Healthcheck:     "",
		ConfigDir:       "",
		DefaultArgs:     []string{},
		Env:             map[string]string{},
	}

	switch language {
	case "rust":
		spec.BuilderImage = "rust:1.77-alpine"
		spec.RuntimeImage = "gcr.io/distroless/cc-debian12"
		spec.BuildDeps = []string{"build-base", "pkgconfig", "openssl-dev"}
		spec.BuildCommand = fmt.Sprintf("cargo build --release --bin %s && cp target/release/%s /app/%s", name, name, name)
	case "go":
		spec.BuilderImage = "golang:1.23-alpine"
		spec.RuntimeImage = "gcr.io/distroless/static-debian12"
		spec.BuildDeps = []string{"build-base", "git"}
		spec.BuildCommand = fmt.Sprintf("CGO_ENABLED=0 go build -o /app/%s .", name)
	case "node":
		spec.BaseTemplate = "alpine"
		spec.RuntimeImage = ""
		spec.BuilderImage = "node:22-alpine"
		spec.BuildDeps = []string{"python3", "make", "g++"}
		spec.BuildCommand = "npm ci --omit=dev"
		spec.RuntimeType = "interpreted"
		spec.RuntimePackages = []string{"nodejs"}
		spec.Healthcheck = "node /healthcheck.js"
	case "python":
		spec.BaseTemplate = "alpine"
		spec.RuntimeImage = ""
		spec.BuilderImage = "python:3.12-alpine"
		spec.BuildCommand = "pip install --no-cache-dir -r requirements.txt"
		spec.RuntimeType = "interpreted"
		spec.RuntimePackages = []string{"python3"}
		spec.Healthcheck = "python -c 'import urllib.request; urllib.request.urlopen(\"http://localhost:8000/health\")'"
	}

	return spec, nil
}

func WriteSpec(spec *types.Spec, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory %s: %w", dir, err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating file %s: %w", path, err)
	}
	defer f.Close()

	encoder := yaml.NewEncoder(f)
	encoder.SetIndent(2)
	if err := encoder.Encode(spec); err != nil {
		return fmt.Errorf("encoding spec: %w", err)
	}
	return nil
}
```

Note: You'll need to add the import for `gopkg.in/yaml.v3` in the file. After creating the file, run `go mod tidy`.

- [ ] **Step 4: Add types import to test file**

Add to `generate_test.go`:
```go
import "github.com/container-factory/tools/pkg/types"
```

- [ ] **Step 5: Run go mod tidy and tests**

```bash
cd /workspace/tools && go mod tidy && go test ./pkg/generate/ -v
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
cd /workspace && git add tools/pkg/generate/ && git commit -m "feat: add spec generation (generate package)"
```

---

### Task 4: Validate Package + Tests

**Files:**
- Create: `tools/pkg/validate/validate.go`
- Create: `tools/pkg/validate/validate_test.go`
- Create: `tools/pkg/validate/testdata/valid.yaml`
- Create: `tools/pkg/validate/testdata/invalid-name.yaml`
- Create: `tools/pkg/validate/testdata/root-uid.yaml`
- Create: `tools/pkg/validate/testdata/distroless-with-runtime-pkgs.yaml`

**Interfaces:**
- Consumes: `types.Spec`
- Produces: `func Validate(spec *types.Spec) []error` — returns list of all policy violations

- [ ] **Step 1: Write the test file**

```go
// validate_test.go
package validate

import (
	"testing"

	"github.com/container-factory/tools/pkg/types"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name       string
		spec       *types.Spec
		wantErrors int
	}{
		{
			name: "valid spec",
			spec: &types.Spec{
				Name:         "my-app",
				Source:       "https://github.com/org/app",
				Language:     "go",
				BaseTemplate: "distroless",
				UID:          65532,
				GID:          65532,
				Ports:        []int{8080},
			},
			wantErrors: 0,
		},
		{
			name: "invalid name",
			spec: &types.Spec{
				Name:         "my app!",
				Source:       "https://github.com/org/app",
				Language:     "go",
				BaseTemplate: "distroless",
				UID:          65532,
				GID:          65532,
			},
			wantErrors: 1,
		},
		{
			name: "root uid",
			spec: &types.Spec{
				Name:         "my-app",
				Source:       "https://github.com/org/app",
				Language:     "go",
				BaseTemplate: "distroless",
				UID:          0,
				GID:          65532,
			},
			wantErrors: 1,
		},
		{
			name: "root gid",
			spec: &types.Spec{
				Name:         "my-app",
				Source:       "https://github.com/org/app",
				Language:     "go",
				BaseTemplate: "distroless",
				UID:          65532,
				GID:          0,
			},
			wantErrors: 1,
		},
		{
			name: "invalid template",
			spec: &types.Spec{
				Name:         "my-app",
				Source:       "https://github.com/org/app",
				Language:     "go",
				BaseTemplate: "windows",
				UID:          65532,
				GID:          65532,
			},
			wantErrors: 1,
		},
		{
			name: "distroless with runtime packages",
			spec: &types.Spec{
				Name:            "my-app",
				Source:          "https://github.com/org/app",
				Language:        "go",
				BaseTemplate:    "distroless",
				UID:             65532,
				GID:             65532,
				RuntimePackages: []string{"curl"},
			},
			wantErrors: 1,
		},
		{
			name: "ports not list",
			spec: &types.Spec{
				Name:         "my-app",
				Source:       "https://github.com/org/app",
				Language:     "go",
				BaseTemplate: "alpine",
				UID:          65532,
				GID:          65532,
				Ports:        []int{}, // valid: empty list is fine
			},
			wantErrors: 0,
		},
		{
			name: "missing required fields",
			spec: &types.Spec{
				// all fields empty
			},
			wantErrors: 6, // name, source, language, base_template, uid, gid
		},
		{
			name: "uid below minimum",
			spec: &types.Spec{
				Name:         "my-app",
				Source:       "https://github.com/org/app",
				Language:     "go",
				BaseTemplate: "alpine",
				UID:          999,
				GID:          65532,
			},
			wantErrors: 1, // uid < 1000
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := Validate(tt.spec)
			if len(errs) != tt.wantErrors {
				t.Errorf("Validate() returned %d errors, want %d. Errors: %v", len(errs), tt.wantErrors, errs)
			}
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /workspace/tools && go test ./pkg/validate/ -v 2>&1 || true
```

Expected: compilation errors.

- [ ] **Step 3: Write implementation**

```go
// validate.go
package validate

import (
	"fmt"
	"regexp"

	"github.com/container-factory/tools/pkg/types"
)

var validNameRE = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var validTemplates = map[string]bool{
	"alpine":     true,
	"debian":     true,
	"distroless": true,
	"scratch":    true,
}

var requiredFields = []string{
	"name", "source", "language", "base_template", "uid", "gid",
}

const securityUIDMin = 1000

func Validate(spec *types.Spec) []error {
	var errs []error

	// Check required fields by name
	checkField := func(name string, present bool) {
		if !present {
			errs = append(errs, fmt.Errorf("missing required field: %s", name))
		}
	}

	checkField("name", spec.Name != "")
	checkField("source", spec.Source != "")
	checkField("language", spec.Language != "")
	checkField("base_template", spec.BaseTemplate != "")
	checkField("uid", spec.UID != 0 || true) // always present (int zero-value check is tricky)
	checkField("gid", spec.GID != 0 || true)

	// Name validation
	if spec.Name != "" && !validNameRE.MatchString(spec.Name) {
		errs = append(errs, fmt.Errorf("invalid name '%s': use only [a-zA-Z0-9_-]", spec.Name))
	}

	// Base template validation
	if spec.BaseTemplate != "" && !validTemplates[spec.BaseTemplate] {
		errs = append(errs, fmt.Errorf("invalid base_template '%s': must be one of alpine, debian, distroless, scratch", spec.BaseTemplate))
	}

	// UID validation
	if spec.UID == 0 {
		errs = append(errs, fmt.Errorf("uid must be non-root (uid=0 is not allowed)"))
	} else if spec.UID < securityUIDMin {
		errs = append(errs, fmt.Errorf("uid %d is below minimum recommended UID %d", spec.UID, securityUIDMin))
	}

	// GID validation
	if spec.GID == 0 {
		errs = append(errs, fmt.Errorf("gid must be non-root (gid=0 is not allowed)"))
	}

	// Distroless/scratch must not have runtime packages
	if spec.BaseTemplate == "distroless" || spec.BaseTemplate == "scratch" {
		if len(spec.RuntimePackages) > 0 {
			errs = append(errs, fmt.Errorf("runtime packages not allowed with base template '%s'", spec.BaseTemplate))
		}
	}

	return errs
}
```

- [ ] **Step 4: Fix required field detection**

The zero-value issue: `spec.UID == 0` could mean "not set" or "intentionally 0". The Python code checks `if field not in spec`, which isn't possible with a struct. Since `UID: 0` is already caught by the "uid must be non-root" check, just check for empty string on string fields. For missing check on uid/gid, we can rely on the non-root checks since 0 is the zero-value for int.

Update the `checkField` calls:
```go
checkField("name", spec.Name != "")
checkField("source", spec.Source != "")
checkField("language", spec.Language != "")
checkField("base_template", spec.BaseTemplate != "")
```

Actually, for the "missing required fields" test case we have `wantErrors: 6` but we're only checking 4 string fields. The uid/gid checks also fire. Let me adjust: the "missing required fields" has all empty, so uid=0 (fires non-root check) and gid=0 (fires non-root check). So we get: name missing, source missing, language missing, base_template missing, uid non-root, gid non-root = 6 errors. That matches.

- [ ] **Step 5: Run tests**

```bash
cd /workspace/tools && go test ./pkg/validate/ -v
```

Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
cd /workspace && git add tools/pkg/validate/ && git commit -m "feat: add metadata validation (validate package)"
```

---

### Task 5: Render Package + Template Conversion + Tests

**Files:**
- Create: `tools/pkg/render/render.go`
- Create: `tools/pkg/render/render_test.go`
- Modify: `templates/alpine/Dockerfile.j2` — convert Jinja2 → Go text/template
- Modify: `templates/debian/Dockerfile.j2` — convert Jinja2 → Go text/template
- Modify: `templates/distroless/Dockerfile.j2` — convert Jinja2 → Go text/template
- Modify: `templates/scratch/Dockerfile.j2` — convert Jinja2 → Go text/template

**Interfaces:**
- Consumes: `types.Spec`
- Produces: `func Render(spec *types.Spec, templatePath string) (string, error)` — renders Dockerfile from template
- Produces: `func RenderToFile(spec *types.Spec, templatePath, outputPath string) error` — renders and writes to file

Template functions registered: `join` (strings.Join), `contains` (strings.Contains).

- [ ] **Step 1: Convert Jinja2 templates to Go text/template syntax**

The conversion mapping:

| Jinja2 | Go text/template |
|--------|-----------------|
| `{{ var }}` | `{{ .Var }}` |
| `{% if cond %}...{% endif %}` | `{{ if .Cond }}...{{ end }}` |
| `{% for key, value in env.items() %}` | `{{ range $key, $value := .Env }}` |
| `{% for item in list %}` | `{{ range .List }}` |
| `{{ item }}` (in range) | `{{ . }}` |
| `{{ var \| join("sep") }}` | `{{ .Var \| join "sep" }}` |
| `'alpine' in builder_image` | `{{ contains .BuilderImage "alpine" }}` |
| `{%- ... %}` | `{{- ... }}` (same trimming) |
| `{% ... -%}` | `{{ ... -}}` (same trimming) |

Field name mapping (snake_case → PascalCase):
- `name` → `Name`, `version` → `Version`, `description` → `Description`
- `build_deps` → `BuildDeps`, `build_command` → `BuildCommand`
- `binary_name` → `BinaryName`, `binary_path` → `BinaryPath`
- `runtime_packages` → `RuntimePackages`, `runtime_image` → `RuntimeImage`
- `app_user` → `AppUser`, `alpine_version` → `AlpineVersion`
- `debian_version` → `DebianVersion`, `config_dir` → `ConfigDir`
- `default_args` → `DefaultArgs`, `builder_image` → `BuilderImage`
- `base_template` → `BaseTemplate`, `builder_image` → `BuilderImage`
- `ports`, `volumes`, `env`, `uid`, `gid`, `healthcheck`
- `runtime_type` → `RuntimeType`, `runtime_image` → `RuntimeImage`

**alpine/Dockerfile.j2:**
```dockerfile
ARG ALPINE_VERSION={{ .AlpineVersion }}

FROM alpine:${ALPINE_VERSION} AS builder
ARG TARGETARCH
ARG TARGETOS
{{- if .BuildDeps }}
RUN apk add --no-cache \
    {{ .BuildDeps | join " \\\n    " }}
{{- end }}
WORKDIR /app
COPY . .
{{- if .BuildCommand }}
RUN set -e; {{ .BuildCommand }}
{{- end }}

FROM alpine:${ALPINE_VERSION}
RUN apk add --no-cache \
    ca-certificates \
    tini{{ if .RuntimePackages }} \
    {{ .RuntimePackages | join " \\\n    " }}{{ end }} \
    && rm -rf /var/cache/apk/*

COPY --chown={{ .UID }}:{{ .GID }} --from=builder {{ .BinaryPath }} /usr/local/bin/{{ .BinaryName }}
RUN addgroup -g {{ .GID }} {{ .AppUser }} \
    && adduser -D -h /home/{{ .AppUser }} -u {{ .UID }} -G {{ .AppUser }} {{ .AppUser }}
{{- if .Env }}
{{- range $key, $value := .Env }}
ENV {{ $key }}={{ $value }}
{{- end }}
{{- end }}

USER {{ .UID }}:{{ .GID }}
{{- if .Healthcheck }}
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD {{ .Healthcheck }}
{{- end }}
{{- if .Ports }}
EXPOSE {{ .Ports | join " " }}
{{- end }}
{{- if .Volumes }}
{{- range .Volumes }}
VOLUME [ "{{ . }}" ]
{{- end }}
{{- end }}

ENTRYPOINT ["/sbin/tini", "--", "/usr/local/bin/{{ .BinaryName }}"]
{{- if .DefaultArgs }}
CMD [{{ .DefaultArgs | join ", " }}]
{{- end }}

LABEL org.opencontainers.image.title="{{ .Name }}" \
      org.opencontainers.image.description="{{ .Description }}" \
      org.opencontainers.image.version="{{ .Version }}" \
      org.opencontainers.image.source="{{ .Source }}" \
      org.opencontainers.image.licenses="{{ .License }}" \
      org.opencontainers.image.base.name="docker.io/library/alpine:${ALPINE_VERSION}"
```

**debian/Dockerfile.j2:**
```dockerfile
ARG DEBIAN_VERSION={{ .DebianVersion }}

FROM debian:${DEBIAN_VERSION}-slim AS builder
ARG TARGETARCH
ARG TARGETOS
{{- if .BuildDeps }}
RUN apt-get update && apt-get install -y --no-install-recommends \
    {{ .BuildDeps | join " \\\n    " }} \
    && rm -rf /var/lib/apt/lists/*
{{- end }}
WORKDIR /app
COPY . .
{{- if .BuildCommand }}
RUN set -e; {{ .BuildCommand }}
{{- end }}

FROM debian:${DEBIAN_VERSION}-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tini{{ if .RuntimePackages }} \
    {{ .RuntimePackages | join " \\\n    " }}{{ end }} \
    && rm -rf /var/lib/apt/lists/* \
    && useradd -m -u {{ .UID }} -g {{ .GID }} {{ .AppUser }}

COPY --chown={{ .UID }}:{{ .GID }} --from=builder {{ .BinaryPath }} /usr/local/bin/{{ .BinaryName }}
{{- if .Env }}
{{- range $key, $value := .Env }}
ENV {{ $key }}={{ $value }}
{{- end }}
{{- end }}

USER {{ .UID }}:{{ .GID }}
{{- if .Healthcheck }}
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD {{ .Healthcheck }}
{{- end }}
{{- if .Ports }}
EXPOSE {{ .Ports | join " " }}
{{- end }}
{{- if .Volumes }}
{{- range .Volumes }}
VOLUME [ "{{ . }}" ]
{{- end }}
{{- end }}

ENTRYPOINT ["/usr/bin/tini", "--", "/usr/local/bin/{{ .BinaryName }}"]
{{- if .DefaultArgs }}
CMD [{{ .DefaultArgs | join ", " }}]
{{- end }}

LABEL org.opencontainers.image.title="{{ .Name }}" \
      org.opencontainers.image.description="{{ .Description }}" \
      org.opencontainers.image.version="{{ .Version }}" \
      org.opencontainers.image.source="{{ .Source }}" \
      org.opencontainers.image.licenses="{{ .License }}" \
      org.opencontainers.image.base.name="docker.io/library/debian:${DEBIAN_VERSION}-slim"
```

**distroless/Dockerfile.j2:**
```dockerfile
ARG BUILDER_IMAGE={{ .BuilderImage }}

FROM ${BUILDER_IMAGE} AS builder
ARG TARGETARCH
ARG TARGETOS
{{- if .BuildDeps }}
{{- if contains .BuilderImage "alpine" }}
RUN apk add --no-cache \
    {{ .BuildDeps | join " \\\n    " }}
{{- else }}
RUN apt-get update && apt-get install -y --no-install-recommends \
    {{ .BuildDeps | join " \\\n    " }} \
    && rm -rf /var/lib/apt/lists/*
{{- end }}
{{- end }}

WORKDIR /app
COPY . .
{{- if .BuildCommand }}
RUN set -e; {{ .BuildCommand }}
{{- end }}

FROM {{ .RuntimeImage }}
ARG TARGETARCH
ARG TARGETOS
COPY --chown={{ .UID }}:{{ .GID }} --from=builder {{ .BinaryPath }} /app/{{ .BinaryName }}
{{- if .ConfigDir }}
COPY --chown={{ .UID }}:{{ .GID }} --from=builder /app/{{ .ConfigDir }} /app/config
{{- end }}
{{- if .Env }}
{{- range $key, $value := .Env }}
ENV {{ $key }}={{ $value }}
{{- end }}
{{- end }}

USER {{ .UID }}:{{ .GID }}
{{- if .Healthcheck }}
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD {{ .Healthcheck }}
{{- end }}
{{- if .Ports }}
EXPOSE {{ .Ports | join " " }}
{{- end }}
{{- if .Volumes }}
{{- range .Volumes }}
VOLUME [ "{{ . }}" ]
{{- end }}
{{- end }}

ENTRYPOINT ["/app/{{ .BinaryName }}"]
{{- if .DefaultArgs }}
CMD [{{ .DefaultArgs | join ", " }}]
{{- end }}

LABEL org.opencontainers.image.title="{{ .Name }}" \
      org.opencontainers.image.description="{{ .Description }}" \
      org.opencontainers.image.version="{{ .Version }}" \
      org.opencontainers.image.source="{{ .Source }}" \
      org.opencontainers.image.licenses="{{ .License }}" \
      org.opencontainers.image.base.name="{{ .RuntimeImage }}" \
      org.opencontainers.image.ref.name="{{ .BuilderImage }}"
```

**scratch/Dockerfile.j2:**
```dockerfile
ARG BUILDER_IMAGE={{ .BuilderImage }}

FROM ${BUILDER_IMAGE} AS builder
ARG TARGETARCH
ARG TARGETOS
{{- if .BuildDeps }}
{{- if contains .BuilderImage "alpine" }}
RUN apk add --no-cache \
    {{ .BuildDeps | join " \\\n    " }}
{{- else }}
RUN apt-get update && apt-get install -y --no-install-recommends \
    {{ .BuildDeps | join " \\\n    " }} \
    && rm -rf /var/lib/apt/lists/*
{{- end }}
{{- end }}

WORKDIR /app
COPY . .
{{- if .BuildCommand }}
RUN set -e; {{ .BuildCommand }}
{{- end }}

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --chown={{ .UID }}:{{ .GID }} --from=builder {{ .BinaryPath }} /{{ .BinaryName }}
{{- if .Env }}
{{- range $key, $value := .Env }}
ENV {{ $key }}={{ $value }}
{{- end }}
{{- end }}

USER {{ .UID }}:{{ .GID }}
{{- if .Healthcheck }}
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD {{ .Healthcheck }}
{{- end }}
{{- if .Ports }}
EXPOSE {{ .Ports | join " " }}
{{- end }}

ENTRYPOINT ["/{{ .BinaryName }}"]
{{- if .DefaultArgs }}
CMD [{{ .DefaultArgs | join ", " }}]
{{- end }}

LABEL org.opencontainers.image.title="{{ .Name }}" \
      org.opencontainers.image.description="{{ .Description }}" \
      org.opencontainers.image.version="{{ .Version }}" \
      org.opencontainers.image.source="{{ .Source }}" \
      org.opencontainers.image.licenses="{{ .License }}" \
      org.opencontainers.image.base.name="scratch" \
      org.opencontainers.image.ref.name="{{ .BuilderImage }}"
```

- [ ] **Step 2: Write the failing test**

```go
// render_test.go
package render

import (
	"testing"

	"github.com/container-factory/tools/pkg/types"
)

func TestRenderAlpine(t *testing.T) {
	spec := &types.Spec{
		Name:          "test-app",
		Version:       "1.0.0",
		Description:   "Test app",
		Source:        "https://github.com/org/test-app",
		License:       "MIT",
		AlpineVersion: "3.20",
		BuildDeps:     []string{"build-base", "git"},
		BuildCommand:  "go build -o /app/test-app .",
		BinaryName:    "test-app",
		BinaryPath:    "/app/test-app",
		UID:           65532,
		GID:           65532,
		AppUser:       "app",
		Healthcheck:   "curl -f http://localhost:8080/health || exit 1",
		Ports:         []int{8080},
		Volumes:       []string{"/data"},
		Env:           map[string]string{"PORT": "8080"},
	}

	result, err := Render(spec, "../../templates/alpine/Dockerfile.j2")
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	checks := []string{
		"FROM alpine:${ALPINE_VERSION} AS builder",
		"build-base",
		"go build -o /app/test-app .",
		"COPY --chown=65532:65532",
		"USER 65532:65532",
		`HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3`,
		`EXPOSE 8080`,
		`VOLUME [ "/data" ]`,
		`ENV PORT=8080`,
		`org.opencontainers.image.title="test-app"`,
	}

	for _, check := range checks {
		if !contains(result, check) {
			t.Errorf("Render() output missing expected string: %q", check)
		}
	}
}

func TestRenderDistroless(t *testing.T) {
	spec := &types.Spec{
		Name:          "test-app",
		Version:       "1.0.0",
		Description:   "Test app",
		Source:        "https://github.com/org/test-app",
		License:       "MIT",
		BuilderImage:  "golang:1.23-alpine",
		RuntimeImage:  "gcr.io/distroless/static-debian12",
		BuildDeps:     []string{"build-base", "git"},
		BuildCommand:  "CGO_ENABLED=0 go build -o /app/test-app .",
		BinaryName:    "test-app",
		BinaryPath:    "/app/test-app",
		UID:           65532,
		GID:           65532,
		AppUser:       "app",
	}

	result, err := Render(spec, "../../templates/distroless/Dockerfile.j2")
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	checks := []string{
		"FROM golang:1.23-alpine AS builder",
		"gcr.io/distroless/static-debian12",
		"apk add --no-cache",
		"ENTRYPOINT [\"/app/test-app\"]",
	}

	for _, check := range checks {
		if !contains(result, check) {
			t.Errorf("Render() output missing expected string: %q", check)
		}
	}
}

func TestRenderScratch(t *testing.T) {
	spec := &types.Spec{
		Name:          "test-app",
		BuilderImage:  "golang:1.23-alpine",
		BuildDeps:     []string{"build-base"},
		BinaryName:    "test-app",
		BinaryPath:    "/app/test-app",
		UID:           65532,
		GID:           65532,
	}

	result, err := Render(spec, "../../templates/scratch/Dockerfile.j2")
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	checks := []string{
		"FROM scratch",
		"ca-certificates.crt",
		`ENTRYPOINT ["/test-app"]`,
	}

	for _, check := range checks {
		if !contains(result, check) {
			t.Errorf("Render() output missing expected string: %q", check)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsStr(s, substr)
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
```

- [ ] **Step 3: Write implementation**

```go
// render.go
package render

import (
	"fmt"
	"os"
	"strings"
	"text/template"

	"github.com/container-factory/tools/pkg/types"
)

func Render(spec *types.Spec, templatePath string) (string, error) {
	tmplContent, err := os.ReadFile(templatePath)
	if err != nil {
		return "", fmt.Errorf("reading template %s: %w", templatePath, err)
	}

	funcMap := template.FuncMap{
		"join":     strings.Join,
		"contains": strings.Contains,
	}

	tmpl, err := template.New("dockerfile").Funcs(funcMap).Parse(string(tmplContent))
	if err != nil {
		return "", fmt.Errorf("parsing template: %w", err)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, spec); err != nil {
		return "", fmt.Errorf("executing template: %w", err)
	}

	return buf.String(), nil
}

func RenderToFile(spec *types.Spec, templatePath, outputPath string) error {
	result, err := Render(spec, templatePath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(outputPath[:strings.LastIndex(outputPath, "/")], 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	if err := os.WriteFile(outputPath, []byte(result), 0644); err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}

	return nil
}
```

- [ ] **Step 4: Run tests**

```bash
cd /workspace/tools && go test ./pkg/render/ -v
```

Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
cd /workspace && git add tools/pkg/render/ templates/alpine/Dockerfile.j2 templates/debian/Dockerfile.j2 templates/distroless/Dockerfile.j2 templates/scratch/Dockerfile.j2
git commit -m "feat: add template rendering (render package) and convert templates to Go syntax"
```

---

### Task 6: Review Package + Tests

**Files:**
- Create: `tools/pkg/review/review.go`
- Create: `tools/pkg/review/review_test.go`

**Interfaces:**
- Consumes: `types.Spec`, Dockerfile content
- Produces: `func CheckSecurity(spec *types.Spec) []string` — security issues
- Produces: `func CheckLabels(dockerfileContent string) []string` — missing OCI labels
- Produces: `func CheckHealthcheck(dockerfileContent string) []string` — missing HEALTHCHECK

- [ ] **Step 1: Write the failing test**

```go
// review_test.go
package review

import (
	"testing"

	"github.com/container-factory/tools/pkg/types"
)

func TestCheckSecurity(t *testing.T) {
	tests := []struct {
		name       string
		spec       *types.Spec
		wantIssues int
	}{
		{
			name: "non-root ok",
			spec: &types.Spec{UID: 65532},
			wantIssues: 0,
		},
		{
			name: "root uid",
			spec: &types.Spec{UID: 0},
			wantIssues: 1,
		},
		{
			name: "package manager in runtime",
			spec: &types.Spec{
				UID:             65532,
				RuntimePackages: []string{"curl", "apt-get", "vim"},
			},
			wantIssues: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues := CheckSecurity(tt.spec)
			if len(issues) != tt.wantIssues {
				t.Errorf("CheckSecurity() = %d issues, want %d. Issues: %v", len(issues), tt.wantIssues, issues)
			}
		})
	}
}

func TestCheckLabels(t *testing.T) {
	goodDockerfile := `LABEL org.opencontainers.image.title="test" \
      org.opencontainers.image.description="test" \
      org.opencontainers.image.version="1.0" \
      org.opencontainers.image.source="https://github.com/org/app" \
      org.opencontainers.image.licenses="MIT"`

	badDockerfile := `LABEL org.opencontainers.image.title="test"`

	tests := []struct {
		name       string
		content    string
		wantIssues int
	}{
		{
			name:       "all labels present",
			content:    goodDockerfile,
			wantIssues: 0,
		},
		{
			name:       "missing labels",
			content:    badDockerfile,
			wantIssues: 4,
		},
		{
			name:       "empty dockerfile",
			content:    "",
			wantIssues: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues := CheckLabels(tt.content)
			if len(issues) != tt.wantIssues {
				t.Errorf("CheckLabels() = %d issues, want %d. Issues: %v", len(issues), tt.wantIssues, issues)
			}
		})
	}
}

func TestCheckHealthcheck(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantIssues int
	}{
		{
			name:       "healthcheck present",
			content:    `HEALTHCHECK --interval=30s CMD curl -f http://localhost:8080/health || exit 1`,
			wantIssues: 0,
		},
		{
			name:       "healthcheck missing",
			content:    `FROM alpine`,
			wantIssues: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues := CheckHealthcheck(tt.content)
			if len(issues) != tt.wantIssues {
				t.Errorf("CheckHealthcheck() = %d issues, want %d. Issues: %v", len(issues), tt.wantIssues, issues)
			}
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /workspace/tools && go test ./pkg/review/ -v 2>&1 || true
```

Expected: compilation errors.

- [ ] **Step 3: Write implementation**

```go
// review.go
package review

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/container-factory/tools/pkg/types"
)

var packageManagers = map[string]bool{
	"apt": true, "apt-get": true, "apk": true,
	"yum": true, "dnf": true, "pip": true, "npm": true, "gem": true,
}

var requiredLabels = []string{
	"org.opencontainers.image.title",
	"org.opencontainers.image.description",
	"org.opencontainers.image.version",
	"org.opencontainers.image.source",
	"org.opencontainers.image.licenses",
}

func CheckSecurity(spec *types.Spec) []string {
	var issues []string

	if spec.UID == 0 {
		issues = append(issues, "Image runs as root (uid=0)")
	}

	var found []string
	for _, pkg := range spec.RuntimePackages {
		if packageManagers[pkg] {
			found = append(found, pkg)
		}
	}
	if len(found) > 0 {
		issues = append(issues, fmt.Sprintf("Package manager(s) found in runtime image: %s", strings.Join(found, ", ")))
	}

	return issues
}

func CheckLabels(content string) []string {
	var issues []string
	for _, label := range requiredLabels {
		pattern := fmt.Sprintf(`LABEL\s+.*%s\s*=`, regexp.QuoteMeta(label))
		matched, _ := regexp.MatchString(pattern, content)
		if !matched {
			issues = append(issues, fmt.Sprintf("Missing required label: %s", label))
		}
	}
	return issues
}

func CheckHealthcheck(content string) []string {
	matched, _ := regexp.MatchString(`^\s*HEALTHCHECK\s`, content)
	if !matched {
		return []string{"Missing HEALTHCHECK instruction"}
	}
	return nil
}
```

- [ ] **Step 4: Run tests**

```bash
cd /workspace/tools && go test ./pkg/review/ -v
```

Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
cd /workspace && git add tools/pkg/review/ && git commit -m "feat: add Dockerfile review (review package)"
```

---

### Task 7: Registry Package + Tests

**Files:**
- Create: `tools/pkg/registry/registry.go`
- Create: `tools/pkg/registry/registry_test.go`

**Interfaces:**
- Consumes: `types.RegistryIndex`
- Produces: `func Read(path string) (*types.RegistryIndex, error)`
- Produces: `func Update(name, version string, path string) (*types.RegistryIndex, error)` — updates index with new entry and writes to disk

- [ ] **Step 1: Write the failing test**

```go
// registry_test.go
package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUpdate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.yaml")

	// First update should create the file
	idx, err := Update("my-app", "1.0.0", path)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if idx.Images["my-app"].Version != "1.0.0" {
		t.Errorf("Version = %q, want %q", idx.Images["my-app"].Version, "1.0.0")
	}

	// Verify file was written
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("Update() did not create file")
	}

	// Second update should add another entry
	idx2, err := Update("other-app", "2.0.0", path)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if idx2.Images["my-app"].Version != "1.0.0" {
		t.Errorf("Previous entry lost: Version = %q", idx2.Images["my-app"].Version)
	}
	if idx2.Images["other-app"].Version != "2.0.0" {
		t.Errorf("New entry Version = %q", idx2.Images["other-app"].Version)
	}
}

func TestRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.yaml")

	// Reading non-existent file should return empty index
	idx, err := Read(path)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if idx.Images == nil {
		t.Errorf("Read() returned nil Images map")
	}

	// Write and read back
	Update("test-app", "3.0.0", path)
	idx, err = Read(path)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if idx.Images["test-app"].Version != "3.0.0" {
		t.Errorf("Read() Version = %q, want %q", idx.Images["test-app"].Version, "3.0.0")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /workspace/tools && go test ./pkg/registry/ -v 2>&1 || true
```

Expected: compilation errors.

- [ ] **Step 3: Write implementation**

```go
// registry.go
package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/container-factory/tools/pkg/types"
	"gopkg.in/yaml.v3"
)

func Read(path string) (*types.RegistryIndex, error) {
	idx := &types.RegistryIndex{
		Images: make(map[string]types.RegistryEntry),
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return idx, nil
		}
		return nil, fmt.Errorf("reading registry file: %w", err)
	}

	if err := yaml.Unmarshal(data, idx); err != nil {
		return nil, fmt.Errorf("parsing registry file: %w", err)
	}

	if idx.Images == nil {
		idx.Images = make(map[string]types.RegistryEntry)
	}

	return idx, nil
}

func Update(name, version, path string) (*types.RegistryIndex, error) {
	idx, err := Read(path)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	idx.Images[name] = types.RegistryEntry{
		Version: version,
		Updated: now,
	}
	idx.Updated = now

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating registry directory: %w", err)
	}

	f, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("writing registry file: %w", err)
	}
	defer f.Close()

	encoder := yaml.NewEncoder(f)
	encoder.SetIndent(2)
	if err := encoder.Encode(idx); err != nil {
		return nil, fmt.Errorf("encoding registry: %w", err)
	}

	return idx, nil
}
```

- [ ] **Step 4: Run tests**

```bash
cd /workspace/tools && go test ./pkg/registry/ -v
```

Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
cd /workspace && git add tools/pkg/registry/ && git commit -m "feat: add registry index management (registry package)"
```

---

### Task 8: Cobra CLI Entry Point

**Files:**
- Create: `tools/cmd/cfctl/main.go`

**Interfaces:**
- Consumes: all packages (analyze, generate, validate, render, review, registry)
- Produces: single `cfctl` binary

- [ ] **Step 1: Write the cobra entry point**

```go
// main.go
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/container-factory/tools/pkg/analyze"
	"github.com/container-factory/tools/pkg/generate"
	"github.com/container-factory/tools/pkg/registry"
	"github.com/container-factory/tools/pkg/render"
	"github.com/container-factory/tools/pkg/review"
	"github.com/container-factory/tools/pkg/types"
	"github.com/container-factory/tools/pkg/validate"
	"github.com/spf13/cobra"
)

var validNameRE = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var (
	imagesDir    = "images"
	templatesDir = "templates"
	registryFile = "registry/index.yaml"
)

func validateName(name string) error {
	if !validNameRE.MatchString(name) {
		return fmt.Errorf("invalid name '%s': use only [a-zA-Z0-9_-]", name)
	}
	return nil
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "cfctl",
		Short: "Container Factory - Docker image generation and publishing pipeline",
	}

	// analyze subcommand
	var analyzeSource string
	var analyzeName string
	var analyzeCmd = &cobra.Command{
		Use:   "analyze",
		Short: "Detect language/runtime from upstream source",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(analyzeName); err != nil {
				return err
			}
			lang, score := analyze.DetectLanguage(analyzeSource)
			fmt.Printf("Detected language: %s (score: %d)\n", lang, score)
			return nil
		},
	}
	analyzeCmd.Flags().StringVar(&analyzeSource, "source", "", "Path to upstream source directory")
	analyzeCmd.Flags().StringVar(&analyzeName, "name", "", "Image name")
	analyzeCmd.MarkFlagRequired("source")
	analyzeCmd.MarkFlagRequired("name")

	// generate subcommand
	var generateName string
	var generateSource string
	var generateLanguage string
	var generateCmd = &cobra.Command{
		Use:   "generate",
		Short: "Produce structured metadata spec",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(generateName); err != nil {
				return err
			}
			spec, err := generate.Generate(generateName, generateSource, generateLanguage)
			if err != nil {
				return fmt.Errorf("generating spec: %w", err)
			}
			specPath := filepath.Join(imagesDir, generateName, "metadata.yaml")
			if err := generate.WriteSpec(spec, specPath); err != nil {
				return fmt.Errorf("writing spec: %w", err)
			}
			fmt.Printf("Generated spec for %s at %s\n", generateName, specPath)
			return nil
		},
	}
	generateCmd.Flags().StringVar(&generateName, "name", "", "Image name")
	generateCmd.Flags().StringVar(&generateSource, "source", "", "Upstream source URL")
	generateCmd.Flags().StringVar(&generateLanguage, "language", "auto", "Programming language")
	generateCmd.MarkFlagRequired("name")
	generateCmd.MarkFlagRequired("source")

	// validate subcommand
	var validateCmd = &cobra.Command{
		Use:   "validate [metadata.yaml path]",
		Short: "Enforce security/standards policies on the spec",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]
			spec, err := readSpec(path)
			if err != nil {
				return err
			}
			errs := validate.Validate(spec)
			if len(errs) > 0 {
				for _, e := range errs {
					fmt.Fprintf(os.Stderr, "ERROR: %v\n", e)
				}
				return fmt.Errorf("validation failed with %d error(s)", len(errs))
			}
			fmt.Printf("Validation passed: %s\n", path)
			return nil
		},
	}

	// render subcommand
	var renderName string
	var renderCmd = &cobra.Command{
		Use:   "render",
		Short: "Render Dockerfile from spec + template",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(renderName); err != nil {
				return err
			}
			specPath := filepath.Join(imagesDir, renderName, "metadata.yaml")
			spec, err := readSpec(specPath)
			if err != nil {
				return err
			}

			templatePath := filepath.Join(templatesDir, spec.BaseTemplate, "Dockerfile.j2")
			if _, err := os.Stat(templatePath); os.IsNotExist(err) {
				return fmt.Errorf("template not found: %s", templatePath)
			}

			outputPath := filepath.Join(imagesDir, renderName, "Dockerfile")
			if err := render.RenderToFile(spec, templatePath, outputPath); err != nil {
				return fmt.Errorf("rendering Dockerfile: %w", err)
			}
			fmt.Printf("Rendered Dockerfile at %s\n", outputPath)
			return nil
		},
	}
	renderCmd.Flags().StringVar(&renderName, "name", "", "Image name")
	renderCmd.MarkFlagRequired("name")

	// review subcommand
	var reviewName string
	var reviewFail bool
	var reviewCmd = &cobra.Command{
		Use:   "review",
		Short: "Check Dockerfile for labels, HEALTHCHECK, security",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(reviewName); err != nil {
				return err
			}
			imageDir := filepath.Join(imagesDir, reviewName)
			specPath := filepath.Join(imageDir, "metadata.yaml")
			dockerfilePath := filepath.Join(imageDir, "Dockerfile")

			spec, err := readSpec(specPath)
			if err != nil {
				return err
			}

			dockerfileContent, err := os.ReadFile(dockerfilePath)
			if err != nil {
				return fmt.Errorf("reading Dockerfile: %w", err)
			}

			var allIssues []string
			allIssues = append(allIssues, review.CheckSecurity(spec)...)
			allIssues = append(allIssues, review.CheckLabels(string(dockerfileContent))...)
			allIssues = append(allIssues, review.CheckHealthcheck(string(dockerfileContent))...)

			if len(allIssues) > 0 {
				fmt.Println("Review issues found:")
				for _, issue := range allIssues {
					fmt.Printf("  - %s\n", issue)
				}
				if reviewFail {
					return fmt.Errorf("review failed with %d issue(s)", len(allIssues))
				}
			} else {
				fmt.Printf("Review passed for %s\n", reviewName)
			}
			return nil
		},
	}
	reviewCmd.Flags().StringVar(&reviewName, "name", "", "Image name")
	reviewCmd.Flags().BoolVar(&reviewFail, "fail", false, "Exit non-zero on issues")
	reviewCmd.MarkFlagRequired("name")

	// update-index subcommand
	var updateIndexName string
	var updateIndexVersion string
	var updateIndexCmd = &cobra.Command{
		Use:   "update-index",
		Short: "Update registry index after publish",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateName(updateIndexName); err != nil {
				return err
			}
			idx, err := registry.Update(updateIndexName, updateIndexVersion, registryFile)
			if err != nil {
				return fmt.Errorf("updating registry index: %w", err)
			}
			fmt.Printf("Updated registry index for %s @ %s (total: %d images)\n",
				updateIndexName, updateIndexVersion, len(idx.Images))
			return nil
		},
	}
	updateIndexCmd.Flags().StringVar(&updateIndexName, "name", "", "Image name")
	updateIndexCmd.Flags().StringVar(&updateIndexVersion, "version", "", "Image version")
	updateIndexCmd.MarkFlagRequired("name")
	updateIndexCmd.MarkFlagRequired("version")

	rootCmd.AddCommand(analyzeCmd, generateCmd, validateCmd, renderCmd, reviewCmd, updateIndexCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func readSpec(path string) (*types.Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading spec: %w", err)
	}

	var spec types.Spec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("parsing spec: %w", err)
	}

	return &spec, nil
}
```

Note: Need to add import for `gopkg.in/yaml.v3`.

- [ ] **Step 2: Add the yaml import to main.go**

Add `gopkg.in/yaml.v3` to imports.

- [ ] **Step 3: Build and test**

```bash
cd /workspace/tools && go mod tidy && go build ./cmd/cfctl/
```

Expected: builds without error, produces `cfctl` binary.

- [ ] **Step 4: Run all tests**

```bash
cd /workspace/tools && go test ./... -v
```

Expected: all tests PASS.

- [ ] **Step 5: Verify CLI works**

```bash
cd /workspace/tools && ./cfctl --help
```

Expected: help text showing all subcommands.

```bash
cd /workspace/tools && ./cfctl validate nonexistent.yaml 2>&1 || true
```

Expected: error message about reading spec.

- [ ] **Step 6: Clean up binary (don't commit it)**

```bash
rm -f /workspace/tools/cfctl
```

- [ ] **Step 7: Commit**

```bash
cd /workspace && git add tools/cmd/cfctl/main.go && git commit -m "feat: add cobra CLI entry point (cfctl)"
```

---

### Task 9: Documentation Updates

**Files:**
- Modify: `README.md` — update CLI examples and requirements
- Modify: `AGENTS.md` — update commands, gotchas, repo layout

- [ ] **Step 1: Update README.md**

Changes needed:
- Replace `python tools/generate.py` → `cfctl` in all CLI examples
- Update Requirements section: `Go 1.22+` instead of `Python 3.12+`
- Remove `pip install pyyaml jinja2`
- Update tools/ description to mention Go
- Add a mention of unit tests

- [ ] **Step 2: Update AGENTS.md**

Changes needed:
- Replace `python tools/*.py` → `./cfctl` in Commands section
- Update Gotchas: remove Jinja2-specific gotchas, add Go template equivalents
- Update Repo layout: `tools/` — Go source, not Python
- Remove references to specific Python functions
- Add note about running tests: `go test ./tools/...`

- [ ] **Step 3: Commit**

```bash
cd /workspace && git add README.md AGENTS.md && git commit -m "docs: update docs for Go rewrite, unit tests, and cfctl CLI"
```
