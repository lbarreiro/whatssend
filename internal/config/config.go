package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

const (
	DataDir    = "data"
	ConfigFile = DataDir + "/config.yaml"
)

const defaultConfig = `app:
  name: WhatsSend

server:
  host: 0.0.0.0
  port: 8082

logging:
  level: info
`

type Config struct {
	App struct {
		Name string `yaml:"name"`
	} `yaml:"app"`

	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`

	Logging struct {
		Level string `yaml:"level"`
	} `yaml:"logging"`
}

func Load() (*Config, error) {

	if err := os.MkdirAll(DataDir, 0755); err != nil {
		return nil, err
	}

	if _, err := os.Stat(ConfigFile); os.IsNotExist(err) {
		if err := os.WriteFile(ConfigFile, []byte(defaultConfig), 0644); err != nil {
			return nil, err
		}
	}

	cfg := &Config{}

	data, err := os.ReadFile(ConfigFile)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
