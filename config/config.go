package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DB_Host     string
	DB_User     string
	DB_Name     string
	DB_Password string
	DB_Port     string
	DB_SSLMode  string

	RedisAddr     string
	RedisPassword string
	RedisDB       int
}

var Instance *Config

func InitConfig() {
	_ = godotenv.Load()

	Instance = &Config{
		DB_Host:     getEnv("DB_HOST", "postgres"),
		DB_User:     getEnv("DB_USER", "postgres"),
		DB_Name:     getEnv("DB_NAME", "climate"),
		DB_Password: getEnv("DB_PASSWORD", "password"),
		DB_Port:     getEnv("DB_PORT", "5432"),
		DB_SSLMode:  getEnv("DB_SSL_MODE", "disable"),

		RedisAddr:     getEnv("REDIS_ADDR", "redis:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),
	}
}

func getEnv(key, temp string) string {
	if value, exist := os.LookupEnv(key); exist {
		return value
	}
	return temp
}

func getEnvAsInt(key string, temp int) int {
	value, exist := os.LookupEnv(key)
	if !exist {
		return temp
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return temp
	}

	return parsed
}
