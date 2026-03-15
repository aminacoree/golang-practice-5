package modules

import (
	"bufio"
	"os"
	"strings"
	"time"
)

type PostgreConfig struct {
	Host        string
	Port        string
	Username    string
	Password    string
	DBName      string
	SSLMode     string
	ExecTimeout time.Duration
}

type AppConfig struct {
	Postgre PostgreConfig
	Server  ServerConfig
}

type ServerConfig struct {
	Port string
}

func LoadAppConfig() *AppConfig {
	_ = loadEnvFile(".env")

	return &AppConfig{
		Postgre: PostgreConfig{
			Host:        getEnv("POSTGRES_HOST", "localhost"),
			Port:        getEnv("POSTGRES_PORT", "5432"),
			Username:    getEnv("POSTGRES_USER", "postgres"),
			Password:    getEnv("POSTGRES_PASSWORD", "postgres"),
			DBName:      getEnv("POSTGRES_DB", "practice5"),
			SSLMode:     getEnv("POSTGRES_SSLMODE", "disable"),
			ExecTimeout: 5 * time.Second,
		},
		Server: ServerConfig{
			Port: getEnv("APP_PORT", "8080"),
		},
	}
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func loadEnvFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key == "" {
			continue
		}

		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}

	return scanner.Err()
}
