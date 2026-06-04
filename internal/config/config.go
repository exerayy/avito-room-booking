package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type DBConfig struct {
	Host     string `yaml:"db_host" env:"DB_HOST" default:"localhost"`
	Port     string `yaml:"db_port" env:"DB_PORT" default:"5432"`
	User     string `yaml:"db_user" env:"DB_USER" default:"postgres"`
	Password string `yaml:"db_password" env:"DB_PASSWORD" default:"postgres"`
	DBName   string `yaml:"db_name" env:"DB_NAME" default:"bookings"`
}

type Config struct {
	LogLevel  string   `yaml:"log_level" env:"LOG_LEVEL" env-default:"DEBUG"`
	DBConfig  DBConfig `yaml:"db"`
	Address   string   `yaml:"address" env:"ADDRESS" env-default:":8080"`
	JWTSecret string   `yaml:"jwt_secret" env:"JWT_SECRET" default:"test-secret-key"`
}

func MustLoad(configPath string) Config {
	var cfg Config

	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
			log.Fatalf("cannot read config %q: %s", configPath, err)
		}
		return cfg
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalf("error reading environment variables: %v", err)
	}
	return cfg
}
