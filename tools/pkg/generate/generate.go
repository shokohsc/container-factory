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
