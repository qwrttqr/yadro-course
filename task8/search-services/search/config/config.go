package config

import (
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	SearchAddress string        `yaml:"search_address" env:"SEARCH_ADDRESS"`
	LogLevel      string        `yaml:"log_level" env:"LOG_LEVEL"`
	LogFile       string        `yaml:"log_file" env:"LOG_FILE"`
	DBAddress     string        `yaml:"db_address" env:"DB_ADDRESS"`
	WordsAddress  string        `yaml:"words_address" env:"WORDS_ADDRESS"`
	IndexTTL      time.Duration `yaml:"index_ttl" env:"INDEX_TTL" env-default:"20s"`

	BrokerAddress string `yaml:"broker_address" env:"BROKER_ADDRESS" env-default:"nats://nats:4222"`
}

func MustLoad(configPath string) Config {
	var cfg Config
	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("cannot read config %q: %s", configPath, err)
	}
	return cfg
}
