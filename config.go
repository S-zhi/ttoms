package main

import (
	"encoding/json"
	"os"
)

type Config struct {
	MySQL    MySQLConfig    `json:"mysql"`
	DeepSeek DeepSeekConfig `json:"deepseek"`
	Server   ServerConfig   `json:"server"`
}

type MySQLConfig struct {
	DSN string `json:"dsn"`
}

type DeepSeekConfig struct {
	APIKey   string `json:"api_key"`
	BaseURL  string `json:"base_url"`
	Model    string `json:"model"`
}

type ServerConfig struct {
	KitexPort string `json:"kitex_port"`
	HTTPPort  string `json:"http_port"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	cfg.applyDefaults()
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.MySQL.DSN == "" {
		c.MySQL.DSN = "root:btoms123@tcp(127.0.0.1:3306)/btoms?charset=utf8mb4&parseTime=true&loc=Local"
	}
	if c.DeepSeek.BaseURL == "" {
		c.DeepSeek.BaseURL = "https://api.deepseek.com"
	}
	if c.DeepSeek.Model == "" {
		c.DeepSeek.Model = "deepseek-chat"
	}
	if c.Server.KitexPort == "" {
		c.Server.KitexPort = ":8888"
	}
	if c.Server.HTTPPort == "" {
		c.Server.HTTPPort = ":9090"
	}
}
