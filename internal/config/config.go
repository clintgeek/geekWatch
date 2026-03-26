package config

import (
	"github.com/spf13/viper"
)

type LogConfig struct {
	Path   string `mapstructure:"path"`
	Source string `mapstructure:"source"`
}

type EndpointConfig struct {
	Url  string `mapstructure:"url"`
	Name string `mapstructure:"name"`
}

type Config struct {
	Logs      []LogConfig      `mapstructure:"logs"`
	Endpoints []EndpointConfig `mapstructure:"endpoints"`
}

func LoadConfig(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
