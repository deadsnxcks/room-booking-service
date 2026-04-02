package config

import (
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env	  		string		   `env:"ENV" env-default:"local"`
	Postgres 	PostgresConfig `env-prefix:"POSTGRES_"`
	HTTP 		HTTPConfig     `env-prefix:"HTTP_"`
	JWT 		JWTConfig      `env-prefix:"JWT_"`
}

type HTTPConfig struct {
	Host 		string 		`env:"HOST" env-default:"localhost"`
	Port 		int    		`env:"PORT" env-default:"8080"`
	HTTPAddress string 		`env:"ADDRESS" env-default:"localhost:8080"`
}

type PostgresConfig struct {
	User     string `env:"USER" env-required:"true"`
	Password string `env:"PASSWORD" env-required:"true"`
	DBName   string `env:"DB_NAME" env-required:"true"`
	Port     int    `env:"PORT" env-default:"5433"`
	Host     string `env:"HOST" env-default:"localhost"`
	URI      string `env:"URI" env-required:"true"`
}

type JWTConfig struct {
	SecretKey string `env:"SECRET_KEY" env-required:"true"`
	TokenTTL  int    `env:"TOKEN_TTL" env-default:"3600"`
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		panic("CONFIG_PATH is not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		panic("config file does not exist at path: " + configPath)
	}

	var cfg Config
	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		panic("cannot read config: " + err.Error())
	}

	return &cfg
}