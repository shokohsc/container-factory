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
			name:       "non-root ok",
			spec:       &types.Spec{UID: 65532},
			wantIssues: 0,
		},
		{
			name:       "root uid",
			spec:       &types.Spec{UID: 0},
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
