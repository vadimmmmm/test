package config

import (
	"os"

	yaml "gopkg.in/yaml.v3"
)

type Config struct {
	Service struct {
		Host    string `yaml:"host"`
		Port    int    `yaml:"port"`
		Workers int    `yaml:"workers"`
	} `yaml:"service"`

	Jaeger struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"jaeger"`

	ProductService struct {
		Host  string `yaml:"host"`
		Port  int    `yaml:"port"`
		Token string `yaml:"token"`
		Limit int    `yaml:"limit"`
		Burst int    `yaml:"burst"`
	} `yaml:"product_service"`

	LomsService struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"loms_service"`
}

func LoadConfig(filename string) (*Config, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var c Config
	if err := yaml.NewDecoder(f).Decode(&c); err != nil {
		return nil, err
	}
	if c.Service.Port == 0 {
		c.Service.Port = 8080
	}
	return &c, nil
}
