package infrastructure

import (
	"github.com/ilyakaznacheev/cleanenv"
	"go.uber.org/zap"
)

type Config struct {
	Database  `env-prefix:"DATABASE_"`
	Cache     `env-prefix:"CACHE_"`
	API       `env-prefix:"API_"`
	Scheduler `env-prefix:"SCHEDULER_"`
	Server    `env-prefix:"SERVER_"`
}

type Database struct {
	Host     string `env:"HOST" env-required:"true" env-description:"Database Host"`
	Port     string `env:"PORT" env-required:"true" env-description:"Database Port"`
	User     string `env:"USER" env-required:"true" env-description:"Database User"`
	Password string `env:"PASSWORD" env-required:"true" env-description:"Database Password"`
	DB       string `env:"DB" env-required:"true" env-description:"Database Name"`
	SSLMode  string `env:"SSL_MODE" env-required:"true" env-description:"Database SSL Mode"`
}

type Cache struct {
	Host     string `env:"HOST" env-required:"true" env-description:"Cache Host"`
	Port     string `env:"PORT" env-required:"true" env-description:"Cache Port"`
	Password string `env:"PASSWORD" env-required:"true" env-description:"Cache Password"`
	DB       int    `env:"DB" env-required:"true" env-description:"Cache Database"`
}

type API struct {
	BASE_URL         string `env:"BASE_URL" env-required:"true" env-description:"API Base URL"`
	Timeout          int    `env:"TIMEOUT" env-required:"true" env-description:"API Timeout"`
	RetryCount       int    `env:"RETRY_COUNT" env-required:"true" env-description:"API Retry Count"`
	RetryWaitTime    int    `env:"RETRY_WAIT_TIME" env-required:"true" env-description:"API Retry Wait Time"`
	RetryMaxWaitTime int    `env:"RETRY_MAX_WAIT_TIME" env-required:"true" env-description:"API Retry Max Wait Time"`
	Debug            bool   `env:"DEBUG" env-required:"true" env-description:"API Debug"`
	APIKey           string `env:"API_KEY" env-required:"true" env-description:"API Key"`
}

type Scheduler struct {
	Interval int `env:"INTERVAL" env-required:"true" env-description:"Scheduler Interval in seconds"`
}

type Server struct {
	Port string `env:"PORT" env-required:"true" env-description:"Server Port"`
}

func NewConfig(logger Logger) (Config, error) {
	var config Config
	if err := cleanenv.ReadEnv(&config); err != nil {
		logger.Error("failed to read environment variables", zap.Error(err))
		return config, err
	}
	return config, nil
}
