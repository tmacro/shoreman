package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
)

type Image struct {
	Name         string   `yaml:"name"`
	FullName     string   `yaml:"fullname"`
	Repository   string   `yaml:"repository"`
	Registry     string   `yaml:"registry"`
	Platforms    []string `yaml:"platforms"`
	Dockerfile   string   `yaml:"dockerfile"`
	Context      string   `yaml:"context"`
	TagLatest    bool     `yaml:"tag_latest"`
	TagDev       bool     `yaml:"tag_dev"`
	TagShortHash bool     `yaml:"tag_short_hash"`
	TagLongHash  bool     `yaml:"tag_long_hash"`
	EnableBuild  bool     `yaml:"enable_build"`
}

func ImageDefaults() Image {
	return Image{
		EnableBuild:  true,
		TagLatest:    true,
		TagShortHash: true,
		TagLongHash:  true,
		Platforms:    []string{"linux/amd64"},
	}
}

func LoadImageConfig(path string) (*Image, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var loaded struct {
		Name         string   `yaml:"name"`
		Repository   string   `yaml:"repository"`
		Registry     string   `yaml:"registry"`
		Platforms    []string `yaml:"platforms"`
		Dockerfile   string   `yaml:"dockerfile"`
		TagLatest    *bool     `yaml:"tag_latest"`
		TagDev       *bool     `yaml:"tag_dev"`
		TagShortHash *bool     `yaml:"tag_short_hash"`
		TagLongHash  *bool     `yaml:"tag_long_hash"`
		EnableBuild  *bool     `yaml:"enable_build"`
	}

	err = yaml.Unmarshal(data, &loaded)
	if err != nil {
		return nil, err
	}

	imageDir := filepath.Dir(path)

	cfg := ImageDefaults()

	if loaded.Name != "" {
		cfg.Name = loaded.Name
	} else {
		cfg.Name = filepath.Base(imageDir)
	}

	cfg.FullName = fmt.Sprintf("%s/%s/%s", cfg.Registry, cfg.Repository, cfg.Name)

	cfg.Repository = loaded.Repository
	cfg.Registry = loaded.Registry

	if len(loaded.Platforms) > 0 {
		cfg.Platforms = loaded.Platforms
	}

	if loaded.Dockerfile != "" {
	cfg.Dockerfile = loaded.Dockerfile
	} else {
		cfg.Dockerfile = filepath.Join(imageDir, "Dockerfile")
	}

	cfg.Context = imageDir

	if (loaded.TagLatest != nil) {
		cfg.TagLatest = *loaded.TagLatest
	}

	if (loaded.TagDev != nil) {
		cfg.TagDev = *loaded.TagDev
	}

	if (loaded.TagShortHash != nil) {
		cfg.TagShortHash = *loaded.TagShortHash
	}

	if (loaded.TagLongHash != nil) {
		cfg.TagLongHash = *loaded.TagLongHash
	}

	if (loaded.EnableBuild != nil) {
		cfg.EnableBuild = *loaded.EnableBuild
	}

	return &cfg, nil
}
