package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	Kafka    KafkaConfig    `yaml:"kafka"`
	Redis    RedisConfig    `yaml:"redis"`
	Gigachat GigachatConfig `yaml:"gigachat"`
	Limits   LimitsConfig   `yaml:"limits"`
}

type DatabaseConfig struct {
	Shards []ShardConfig `yaml:"shards"`
}

type ShardConfig struct {
	ConnString string `yaml:"conn_string"`
	Buckets    []int  `yaml:"buckets"`
}

type KafkaConfig struct {
	Host               string `yaml:"host"`
	Port               int    `yaml:"port"`
	SpendingsTopicName string `yaml:"spendings_topic_name"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type GigachatConfig struct {
	ClientSecret  string `yaml:"client_secret"`
	AuthURL       string `yaml:"auth_url"`
	APIURL        string `yaml:"api_url"`
	CacheTTLHours int    `yaml:"cache_ttl_hours"`
}

type LimitsConfig struct {
	MaxQueryLen int     `yaml:"max_query_len"`
	MinNameLen  int     `yaml:"min_name_len"`
	MaxNameLen  int     `yaml:"max_name_len"`
	MinSum      float64 `yaml:"min_sum"`
	MaxSum      float64 `yaml:"max_sum"`
}

func LoadConfig(filename string) (*Config, error) {
	if filename == "" {
		filename = "config.yaml"
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &config, nil
}
