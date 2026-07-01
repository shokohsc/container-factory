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

	result, err := Render(spec, 	"../../../templates/alpine/Dockerfile.j2")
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

	result, err := Render(spec, 	"../../../templates/distroless/Dockerfile.j2")
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	checks := []string{
		"FROM ${BUILDER_IMAGE} AS builder",
		"gcr.io/distroless/static-debian12",
		"apk add --no-cache",
		`ENTRYPOINT ["/app/test-app"]`,
	}

	for _, check := range checks {
		if !contains(result, check) {
			t.Errorf("Render() output missing expected string: %q", check)
		}
	}
}

func TestRenderScratch(t *testing.T) {
	spec := &types.Spec{
		Name:         "test-app",
		BuilderImage: "golang:1.23-alpine",
		BuildDeps:    []string{"build-base"},
		BinaryName:   "test-app",
		BinaryPath:   "/app/test-app",
		UID:          65532,
		GID:          65532,
	}

	result, err := Render(spec, 	"../../../templates/scratch/Dockerfile.j2")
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
