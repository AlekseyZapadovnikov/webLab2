package conf

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
)

type Config struct {
	Host string `json:"host"`
	ServerPort 	string `json:"serverPort"`
}	

func NewConfig(configPath string) (Config, error) {

	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, fmt.Errorf("Failed to read server configuration json, error = %v", err)
	}
	slog.Info("data read from config file", slog.String("data", string(data)))
	var config Config
	if err = json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("Failed to parse server configuration json, error = %v", err)
	}

	return config, nil

}

func (c *Config) GetHost() string {
	return c.Host
}

func (c *Config) GetServerPort() string {
	return c.ServerPort
}