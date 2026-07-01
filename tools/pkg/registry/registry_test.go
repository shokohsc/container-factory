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
