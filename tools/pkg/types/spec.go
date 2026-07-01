package types

type Spec struct {
	Name            string            `yaml:"name" json:"name"`
	Version         string            `yaml:"version" json:"version"`
	Description     string            `yaml:"description" json:"description"`
	Source          string            `yaml:"source" json:"source"`
	License         string            `yaml:"license" json:"license"`
	Language        string            `yaml:"language" json:"language"`
	RuntimeType     string            `yaml:"runtime_type" json:"runtime_type"`
	BaseTemplate    string            `yaml:"base_template" json:"base_template"`
	BuilderImage    string            `yaml:"builder_image" json:"builder_image"`
	RuntimeImage    string            `yaml:"runtime_image" json:"runtime_image"`
	AlpineVersion   string            `yaml:"alpine_version" json:"alpine_version"`
	DebianVersion   string            `yaml:"debian_version" json:"debian_version"`
	BuildCommand    string            `yaml:"build_command" json:"build_command"`
	BinaryName      string            `yaml:"binary_name" json:"binary_name"`
	BinaryPath      string            `yaml:"binary_path" json:"binary_path"`
	BuildDeps       []string          `yaml:"build_deps" json:"build_deps"`
	RuntimePackages []string          `yaml:"runtime_packages" json:"runtime_packages"`
	UID             int               `yaml:"uid" json:"uid"`
	GID             int               `yaml:"gid" json:"gid"`
	AppUser         string            `yaml:"app_user" json:"app_user"`
	Ports           []int             `yaml:"ports" json:"ports"`
	Volumes         []string          `yaml:"volumes" json:"volumes"`
	Healthcheck     string            `yaml:"healthcheck" json:"healthcheck"`
	ConfigDir       string            `yaml:"config_dir" json:"config_dir"`
	DefaultArgs     []string          `yaml:"default_args" json:"default_args"`
	Env             map[string]string `yaml:"env" json:"env"`
}
