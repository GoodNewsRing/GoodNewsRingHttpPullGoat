package config

import (
	"log"
	"os"
	"strconv"
)

// Config 应用配置
type Config struct {
	Port             string
	Host             string
	UpdateInterval   int // 数据更新间隔（秒）
	LogLevel         string
	DefaultAuthToken string
}

// GetConfig 获取配置
func GetConfig() *Config {
	return &Config{
		Port:             getEnv("PORT", "62571"),
		Host:             getEnv("HOST", "0.0.0.0"),
		UpdateInterval:   getEnvAsInt("UPDATE_INTERVAL", 1), // 每秒更新一次数据
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		DefaultAuthToken: getEnv("DEFAULT_AUTH_TOKEN", "pull-goat-default-token"),
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt 获取环境变量并转换为整数
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		} else {
			log.Printf("Warning: Invalid integer value for %s: %s, using default: %d", key, value, defaultValue)
		}
	}
	return defaultValue
}
