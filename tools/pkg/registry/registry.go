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
