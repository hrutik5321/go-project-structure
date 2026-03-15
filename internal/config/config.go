package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	DBDriverMongo    = "mongo"
	DBDriverPostgres = "postgres"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Mongo    MongoConfig
	Postgres PostgresConfig
	Logger   LoggerConfig
}

type ServerConfig struct {
	Port              int
	Environment       string
	ReadHeaderTimeout time.Duration
	RequestTimeout    time.Duration
	ShutdownTimeout   time.Duration
}

type DatabaseConfig struct {
	Driver string
}

type MongoConfig struct {
	URI             string
	Database        string
	ConnectTimeout  time.Duration
	OperationTimout time.Duration
}

type PostgresConfig struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnectTimeout  time.Duration
}

type LoggerConfig struct {
	Level string
}

func Load() (*Config, error) {
	_ = godotenv.Load(".env")
	if _, err := os.Stat(".env"); os.IsNotExist(err) {
		_ = godotenv.Load(".env.example")
	}

	cfg := &Config{
		Server: ServerConfig{
			Port:              getEnvAsInt("APP_PORT", 8080),
			Environment:       getEnv("APP_ENV", "development"),
			ReadHeaderTimeout: getEnvAsDuration("APP_READ_HEADER_TIMEOUT", 5*time.Second),
			RequestTimeout:    getEnvAsDuration("APP_REQUEST_TIMEOUT", 10*time.Second),
			ShutdownTimeout:   getEnvAsDuration("APP_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		Database: DatabaseConfig{
			Driver: strings.ToLower(getEnv("DB_DRIVER", DBDriverPostgres)),
		},
		Mongo: MongoConfig{
			URI:             getEnv("MONGO_URI", "mongodb://localhost:27017"),
			Database:        getEnv("MONGO_DB", "appdb"),
			ConnectTimeout:  getEnvAsDuration("MONGO_CONNECT_TIMEOUT", 10*time.Second),
			OperationTimout: getEnvAsDuration("MONGO_OPERATION_TIMEOUT", 10*time.Second),
		},
		Postgres: PostgresConfig{
			DSN:             getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/appdb?sslmode=disable"),
			MaxOpenConns:    getEnvAsInt("POSTGRES_MAX_OPEN_CONNS", 20),
			MaxIdleConns:    getEnvAsInt("POSTGRES_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getEnvAsDuration("POSTGRES_CONN_MAX_LIFETIME", 30*time.Minute),
			ConnectTimeout:  getEnvAsDuration("POSTGRES_CONNECT_TIMEOUT", 10*time.Second),
		},
		Logger: LoggerConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
	}

	if cfg.Database.Driver != DBDriverMongo && cfg.Database.Driver != DBDriverPostgres {
		return nil, fmt.Errorf("invalid DB_DRIVER: %s", cfg.Database.Driver)
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	v := getEnv(key, "")
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvAsDuration(key string, fallback time.Duration) time.Duration {
	v := getEnv(key, "")
	if v == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return parsed
}
