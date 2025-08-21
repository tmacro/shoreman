package config

import (
	"os"

	"github.com/goccy/go-yaml"
)

type Shoreman struct {
	RepositoryPath    string
	Prefix            string
	DryRun            bool
	Verbose           bool
	ImageDefaultsPath string
	GitReference      string
}

func LoadShoremanConfig(path string) (*Shoreman, error) {
	cfg := Shoreman{}

	if _, err := os.Stat(path); err == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		var loaded struct {
			RepositoryPath    string `yaml:"repository_path"`
			Prefix            string `yaml:"prefix"`
			DryRun            *bool  `yaml:"dry_run"`
			Verbose           *bool  `yaml:"verbose"`
			ImageDefaultsPath string `yaml:"image_defaults_path"`
		}

		err = yaml.Unmarshal(data, &loaded)
		if err != nil {
			return nil, err
		}

		cfg.RepositoryPath = loaded.RepositoryPath
		cfg.Prefix = loaded.Prefix
		cfg.ImageDefaultsPath = loaded.ImageDefaultsPath

		if loaded.DryRun != nil {
			cfg.DryRun = *loaded.DryRun
		}

		if loaded.Verbose != nil {
			cfg.Verbose = *loaded.Verbose
		}
	}

	return &cfg, nil
}
