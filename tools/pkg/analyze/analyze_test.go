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
