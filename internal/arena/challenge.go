package arena

import (
	"embed"
	"fmt"
	"path"

	"gopkg.in/yaml.v3"
)

//go:embed challenges
var challengeFS embed.FS

type Challenge struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Language    string            `yaml:"language"`
	TimeLimit   int               `yaml:"time_limit"` // seconds
	Prompt      string            `yaml:"prompt"`
	SetupCmd    string            `yaml:"setup_cmd"`
	BuildCmd    string            `yaml:"build_cmd"`
	TestCmd     string            `yaml:"test_cmd"`
	TestCount   int               `yaml:"test_count"`
	Weights     ScoreWeights      `yaml:"weights"`
	Files       map[string]string `yaml:"files"` // starter files
}

type ScoreWeights struct {
	Tests      float64 `yaml:"tests"`
	Speed      float64 `yaml:"speed"`
	Efficiency float64 `yaml:"efficiency"`
	SelfHeal   float64 `yaml:"self_heal"`
}

func LoadChallenge(name string) (*Challenge, error) {
	filename := name + ".yaml"
	data, err := challengeFS.ReadFile(path.Join("challenges", filename))
	if err != nil {
		return nil, fmt.Errorf("challenge %q not found: %w", name, err)
	}

	var ch Challenge
	if err := yaml.Unmarshal(data, &ch); err != nil {
		return nil, fmt.Errorf("invalid challenge YAML: %w", err)
	}
	return &ch, nil
}

func ListChallenges() ([]string, error) {
	entries, err := challengeFS.ReadDir("challenges")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			n := e.Name()
			names = append(names, n[:len(n)-5]) // strip .yaml
		}
	}
	return names, nil
}
