package generate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/container-factory/tools/pkg/analyze"
	"github.com/container-factory/tools/pkg/llm"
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

func GenerateWithLLM(name, source, sourceDir string, client *llm.Client, promptsDir string) (*types.Spec, error) {
	promptPath := filepath.Join(promptsDir, "dockerfile-system-prompt.md")
	systemPrompt, err := os.ReadFile(promptPath)
	if err != nil {
		return nil, fmt.Errorf("reading system prompt: %w", err)
	}

	analysis, err := analyzeSource(sourceDir)
	if err != nil {
		return nil, fmt.Errorf("analyzing source: %w", err)
	}

	userPrompt := fmt.Sprintf("Project: %s\nSource: %s\n\nSource Analysis:\n%s", name, source, analysis)

	response, err := client.Chat(string(systemPrompt), userPrompt)
	if err != nil {
		return nil, fmt.Errorf("LLM call: %w", err)
	}

	jsonStr := extractJSON(response)
	if jsonStr == "" {
		return nil, fmt.Errorf("no JSON found in LLM response:\n%s", response)
	}

	var spec types.Spec
	if err := json.Unmarshal([]byte(jsonStr), &spec); err != nil {
		return nil, fmt.Errorf("parsing LLM response as JSON: %w\nRaw response:\n%s", err, response)
	}

	spec.Name = name
	spec.Source = source

	return &spec, nil
}

func analyzeSource(dir string) (string, error) {
	var b strings.Builder

	lang, score := analyze.DetectLanguage(dir)
	fmt.Fprintf(&b, "Detected language: %s (confidence: %d)\n\n", lang, score)
	fmt.Fprintf(&b, "File tree:\n")

	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		if rel == "." {
			return nil
		}
		if strings.HasPrefix(info.Name(), ".") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() {
			fmt.Fprintf(&b, "  %s/\n", rel)
		} else {
			fmt.Fprintf(&b, "  %s\n", rel)
		}
		return nil
	})

	keyFiles := []string{"Dockerfile", "Makefile", "go.mod", "go.sum", "Cargo.toml", "package.json", "pyproject.toml", "requirements.txt", "CMakeLists.txt", "build.gradle", "pom.xml", "Gemfile", ".gitignore", "Dockerfile.distroless"}
	for _, f := range keyFiles {
		path := filepath.Join(dir, f)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "\n--- %s ---\n%s\n", f, string(data))
	}

	return b.String(), nil
}

func extractJSON(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		raw = strings.TrimPrefix(raw, "```json")
		raw = strings.TrimPrefix(raw, "```")
		if idx := strings.LastIndex(raw, "```"); idx >= 0 {
			raw = raw[:idx]
		}
		raw = strings.TrimSpace(raw)
	}
	return raw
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
