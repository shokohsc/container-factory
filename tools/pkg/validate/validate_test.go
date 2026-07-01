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
				Ports:        []int{},
			},
			wantErrors: 0,
		},
		{
			name: "missing required fields",
			spec: &types.Spec{
				// all fields empty
			},
			wantErrors: 6,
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
			wantErrors: 1,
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
