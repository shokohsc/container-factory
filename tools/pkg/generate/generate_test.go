package generate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/container-factory/tools/pkg/types"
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
