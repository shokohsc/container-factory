package types

type RegistryEntry struct {
	Version string `yaml:"version"`
	Updated string `yaml:"updated"`
}

type RegistryIndex struct {
	Images  map[string]RegistryEntry `yaml:"images"`
	Updated string                   `yaml:"updated"`
}
