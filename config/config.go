package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server ServerConfig `yaml:"server"`
	Gemini GeminiConfig `yaml:"gemini"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int `yaml:"port"`
}

// GeminiConfig Gemini AI 配置
type GeminiConfig struct {
	APIKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
	Enabled bool   `yaml:"enabled"`
}

// LoadConfig 从 YAML 文件加载配置
func LoadConfig(configPath string) (*Config, error) {
	// 如果没有指定配置文件路径，使用默认路径
	if configPath == "" {
		configPath = "config.yaml"
	}

	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析 YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 设置默认值
	if config.Server.Port == 0 {
		config.Server.Port = 8080
	}
	if config.Gemini.Model == "" {
		config.Gemini.Model = "gemini-pro"
	}

	// 如果没有 API Key，禁用 Gemini
	if config.Gemini.APIKey == "" {
		config.Gemini.Enabled = false
	}

	return &config, nil
}

// GetServerPort 获取服务器端口
func (c *Config) GetServerPort() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}

// IsGeminiEnabled 检查 Gemini 是否启用
func (c *Config) IsGeminiEnabled() bool {
	return c.Gemini.Enabled && c.Gemini.APIKey != ""
}
