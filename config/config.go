package config

import (
	"os"
	"log/slog"
	"gopkg.in/yaml.v2"
)

type VCenterConfig struct {
	Env            string   `yaml:"env"`
	Server         string   `yaml:"server"`
	Username       string   `yaml:"username"`
	Password       string   `yaml:"password"`
	Datacenter     string   `yaml:"datacenter"`
	Folder         string   `yaml:"folder"`
	ExcludedFolders []string `yaml:"excluded_folders"` // Add this field
	ProxyJump	   string	`yaml:"proxyjump"`
}

type Config struct {
	Vcenters []VCenterConfig `yaml:"vcenters"`
}

func LoadConfig() (*Config, error) {
	data, err := os.ReadFile("./config.yml")
	if err != nil {
		return nil, err
	}
	var config Config
	err = yaml.Unmarshal(data, &config)
	for _, vcenter := range config.Vcenters {
		slog.Info("Loaded vCenter config", "env", vcenter.Env, "server", vcenter.Server)
	}
	if err != nil {
		return nil, err
	}
	return &config, nil
}
