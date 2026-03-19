package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	AnthropicAPIKey string `yaml:"anthropic_api_key"`
	OpenAIAPIKey    string `yaml:"openai_api_key"`
}

func Load() (*Config, error) {
	cfg := &Config{}

	// Try env vars first
	cfg.AnthropicAPIKey = os.Getenv("ANTHROPIC_API_KEY")
	cfg.OpenAIAPIKey = os.Getenv("OPENAI_API_KEY")

	// Fallback to config file for missing keys
	if cfg.AnthropicAPIKey == "" || cfg.OpenAIAPIKey == "" {
		fileCfg, err := loadFromFile()
		if err == nil {
			if cfg.AnthropicAPIKey == "" {
				cfg.AnthropicAPIKey = fileCfg.AnthropicAPIKey
			}
			if cfg.OpenAIAPIKey == "" {
				cfg.OpenAIAPIKey = fileCfg.OpenAIAPIKey
			}
		}
	}

	return cfg, nil
}

func loadFromFile() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(home, ".codeclash", "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config file: %w", err)
	}
	return &cfg, nil
}

func (c *Config) KeyForAgent(name string) (string, error) {
	switch name {
	case "claude":
		if c.AnthropicAPIKey == "" {
			return "", fmt.Errorf("ANTHROPIC_API_KEY not set.\n\nSet it via:\n  export ANTHROPIC_API_KEY=sk-ant-...\nor in ~/.codeclash/config.yaml:\n  anthropic_api_key: sk-ant-...")
		}
		return c.AnthropicAPIKey, nil
	case "gpt4":
		if c.OpenAIAPIKey == "" {
			return "", fmt.Errorf("OPENAI_API_KEY not set.\n\nSet it via:\n  export OPENAI_API_KEY=sk-...\nor in ~/.codeclash/config.yaml:\n  openai_api_key: sk-...")
		}
		return c.OpenAIAPIKey, nil
	default:
		return "", fmt.Errorf("unknown agent: %s (supported: claude, gpt4)", name)
	}
}
