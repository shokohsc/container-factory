package types

type Spec struct {
	Name            string            `yaml:"name"`
	Version         string            `yaml:"version"`
	Description     string            `yaml:"description"`
	Source          string            `yaml:"source"`
	License         string            `yaml:"license"`
	Language        string            `yaml:"language"`
	RuntimeType     string            `yaml:"runtime_type"`
	BaseTemplate    string            `yaml:"base_template"`
	BuilderImage    string            `yaml:"builder_image"`
	RuntimeImage    string            `yaml:"runtime_image"`
	AlpineVersion   string            `yaml:"alpine_version"`
	DebianVersion   string            `yaml:"debian_version"`
	BuildCommand    string            `yaml:"build_command"`
	BinaryName      string            `yaml:"binary_name"`
	BinaryPath      string            `yaml:"binary_path"`
	BuildDeps       []string          `yaml:"build_deps"`
	RuntimePackages []string          `yaml:"runtime_packages"`
	UID             int               `yaml:"uid"`
	GID             int               `yaml:"gid"`
	AppUser         string            `yaml:"app_user"`
	Ports           []int             `yaml:"ports"`
	Volumes         []string          `yaml:"volumes"`
	Healthcheck     string            `yaml:"healthcheck"`
	ConfigDir       string            `yaml:"config_dir"`
	DefaultArgs     []string          `yaml:"default_args"`
	Env             map[string]string `yaml:"env"`
}
