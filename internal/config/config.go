// Package config 负责加载和管理应用程序的配置。
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// 全局配置变量，存储从配置文件加载的所有设置。
var Conf Config

var confMu sync.RWMutex

const runtimeAIConfigPath = "./configs/runtime-ai-config.yaml"

// Config 是整个应用程序的配置结构体，与 config.yaml 文件结构对应。
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	Database      DatabaseConfig      `mapstructure:"database"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	Log           LogConfig           `mapstructure:"log"`
	Kafka         KafkaConfig         `mapstructure:"kafka"`
	Tika          TikaConfig          `mapstructure:"tika"`
	Elasticsearch ElasticsearchConfig `mapstructure:"elasticsearch"`
	MinIO         MinIOConfig         `mapstructure:"minio"`
	Embedding     EmbeddingConfig     `mapstructure:"embedding"`
	LLM           LLMConfig           `mapstructure:"llm"`
	AI            AIConfig            `mapstructure:"ai"`
}

// ServerConfig 存储服务器相关的配置。
type ServerConfig struct {
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

// DatabaseConfig 存储所有数据库连接的配置。
type DatabaseConfig struct {
	MySQL MySQLConfig `mapstructure:"mysql"`
	Redis RedisConfig `mapstructure:"redis"`
}

// MySQLConfig 存储 MySQL 数据库的配置。
type MySQLConfig struct {
	DSN string `mapstructure:"dsn"`
}

// RedisConfig 存储 Redis 的配置。
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// JWTConfig 存储 JWT 相关的配置。
type JWTConfig struct {
	Secret                 string `mapstructure:"secret"`
	AccessTokenExpireHours int    `mapstructure:"access_token_expire_hours"`
	RefreshTokenExpireDays int    `mapstructure:"refresh_token_expire_days"`
}

// LogConfig 存储日志相关的配置。
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	OutputPath string `mapstructure:"output_path"`
}

// KafkaConfig 存储 Kafka 相关的配置。
type KafkaConfig struct {
	Brokers string `mapstructure:"brokers"`
	Topic   string `mapstructure:"topic"`
}

// TikaConfig 存储 Tika 服务器相关的配置。
type TikaConfig struct {
	ServerURL string `mapstructure:"server_url"`
}

// ElasticsearchConfig 存储 Elasticsearch 相关的配置。
type ElasticsearchConfig struct {
	Addresses string `mapstructure:"addresses"`
	Username  string `mapstructure:"username"`
	Password  string `mapstructure:"password"`
	IndexName string `mapstructure:"index_name"`
}

// MinIOConfig 存储 MinIO 对象存储的配置。
type MinIOConfig struct {
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	UseSSL          bool   `mapstructure:"use_ssl"`
	BucketName      string `mapstructure:"bucket_name"`
}

// EmbeddingConfig 存储 Embedding 模型相关的配置。
type EmbeddingConfig struct {
	APIKey     string `mapstructure:"api_key" json:"api_key" yaml:"api_key"`
	BaseURL    string `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	Model      string `mapstructure:"model" json:"model" yaml:"model"`
	Dimensions int    `mapstructure:"dimensions" json:"dimensions" yaml:"dimensions"`
}

// LLMConfig 存储大语言模型相关的配置。
type LLMConfig struct {
	APIKey     string              `mapstructure:"api_key" json:"api_key" yaml:"api_key"`
	BaseURL    string              `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	Model      string              `mapstructure:"model" json:"model" yaml:"model"`
	Generation LLMGenerationConfig `mapstructure:"generation" json:"generation" yaml:"generation"`
	Prompt     LLMPromptConfig     `mapstructure:"prompt" json:"prompt" yaml:"prompt"`
}

// LLMGenerationConfig 配置生成相关参数（可选）。
type LLMGenerationConfig struct {
	Temperature float64 `mapstructure:"temperature" json:"temperature" yaml:"temperature"`
	TopP        float64 `mapstructure:"top_p" json:"top_p" yaml:"top_p"`
	MaxTokens   int     `mapstructure:"max_tokens" json:"max_tokens" yaml:"max_tokens"`
}

// LLMPromptConfig 配置系统提示与上下文包裹格式（可选）。
type LLMPromptConfig struct {
	Rules        string `mapstructure:"rules" json:"rules" yaml:"rules"`
	RefStart     string `mapstructure:"ref_start" json:"ref_start" yaml:"ref_start"`
	RefEnd       string `mapstructure:"ref_end" json:"ref_end" yaml:"ref_end"`
	NoResultText string `mapstructure:"no_result_text" json:"no_result_text" yaml:"no_result_text"`
}

// AIConfig 对齐 Java 的 ai.prompt/ai.generation（连字符键）
type AIConfig struct {
	Generation AIGenerationConfig `mapstructure:"generation"`
	Prompt     AIPromptConfig     `mapstructure:"prompt"`
}

type AIGenerationConfig struct {
	Temperature float64 `mapstructure:"temperature"`
	TopP        float64 `mapstructure:"top-p"`
	MaxTokens   int     `mapstructure:"max-tokens"`
}

type AIPromptConfig struct {
	Rules        string `mapstructure:"rules"`
	RefStart     string `mapstructure:"ref-start"`
	RefEnd       string `mapstructure:"ref-end"`
	NoResultText string `mapstructure:"no-result-text"`
}

// Init 初始化配置加载，从指定的路径读取 YAML 文件并解析到 Conf 变量中。
func Init(configPath string) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		panic(fmt.Errorf("读取配置文件失败: %w", err))
	}

	if err := viper.Unmarshal(&Conf); err != nil {
		panic(fmt.Errorf("无法将配置解析到结构体中: %w", err))
	}

	if err := loadRuntimeAIConfig(runtimeAIConfigPath); err != nil {
		panic(fmt.Errorf("无法加载运行时 AI 配置: %w", err))
	}
}

// AIModelConfig 是后台可视化配置页读写的模型配置。
type AIModelConfig struct {
	Embedding EmbeddingConfig `json:"embedding" yaml:"embedding"`
	LLM       LLMConfig       `json:"llm" yaml:"llm"`
}

// GetAIModelConfig 返回当前运行中的模型配置副本。
func GetAIModelConfig() AIModelConfig {
	confMu.RLock()
	defer confMu.RUnlock()

	return AIModelConfig{
		Embedding: Conf.Embedding,
		LLM:       Conf.LLM,
	}
}

// UpdateAIModelConfig 更新内存配置并持久化到运行时配置文件。
func UpdateAIModelConfig(next AIModelConfig) error {
	confMu.Lock()
	Conf.Embedding = next.Embedding
	Conf.LLM = next.LLM
	confMu.Unlock()

	return saveRuntimeAIConfig(runtimeAIConfigPath, next)
}

// GetEmbeddingConfig 返回当前运行中的 Embedding 配置副本。
func GetEmbeddingConfig() EmbeddingConfig {
	confMu.RLock()
	defer confMu.RUnlock()

	return Conf.Embedding
}

// GetLLMConfig 返回当前运行中的 LLM 配置副本。
func GetLLMConfig() LLMConfig {
	confMu.RLock()
	defer confMu.RUnlock()

	return Conf.LLM
}

func loadRuntimeAIConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var runtimeConfig AIModelConfig
	if err := yaml.Unmarshal(data, &runtimeConfig); err != nil {
		return err
	}

	confMu.Lock()
	if runtimeConfig.Embedding.Model != "" {
		Conf.Embedding = runtimeConfig.Embedding
	}
	if runtimeConfig.LLM.Model != "" {
		Conf.LLM = runtimeConfig.LLM
	}
	confMu.Unlock()

	return nil
}

func saveRuntimeAIConfig(path string, cfg AIModelConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}
