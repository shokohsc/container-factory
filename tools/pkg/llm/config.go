package llm

import "os"

const (
	DefaultBaseURL = "https://api.openai.com/v1"
	DefaultModel   = "gpt-4o"
)

type Config struct {
	Enabled bool
	BaseURL string
	APIKey  string
	Model   string
}

func ResolveConfig(llmFlag bool, providerFlag, modelFlag string) Config {
	provider := providerFlag
	if provider == "" {
		provider = os.Getenv("CFCTL_LLM_PROVIDER")
	}
	if provider == "" {
		provider = "default"
	}

	var cfg Config
	cfg.Enabled = llmFlag || os.Getenv("CFCTL_LLM_ENABLED") == "true"

	switch provider {
	case "homelab":
		cfg.BaseURL = os.Getenv("CFCTL_LLM_HOMELAB_BASE_URL")
		cfg.APIKey = os.Getenv("CFCTL_LLM_HOMELAB_API_KEY")
		cfg.Model = os.Getenv("CFCTL_LLM_HOMELAB_MODEL")
		if cfg.Model == "" {
			cfg.Model = "llama3"
		}
	default:
		cfg.BaseURL = os.Getenv("CFCTL_LLM_BASE_URL")
		cfg.APIKey = os.Getenv("CFCTL_LLM_API_KEY")
		cfg.Model = os.Getenv("CFCTL_LLM_MODEL")
		if cfg.BaseURL == "" {
			cfg.BaseURL = DefaultBaseURL
		}
		if cfg.Model == "" {
			cfg.Model = DefaultModel
		}
	}

	if modelFlag != "" {
		cfg.Model = modelFlag
	}

	return cfg
}
