package config

import (
	"fmt"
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
	User     string `env:"USER" env-default:"postgres"`
    Password string `env:"PASSWORD" env-default:"postgres"`
    DBName   string `env:"DB_NAME" env-default:"booking_db"`
    Port     int    `env:"PORT" env-default:"5432"`
    Host     string `env:"HOST" env-default:"localhost"`
}

type JWTConfig struct {
	SecretKey string `env:"SECRET_KEY" env-default:"verysecretkey"`
    TokenTTL  int    `env:"TOKEN_TTL" env-default:"3600"`
}

func MustLoad() *Config {
    configPath := os.Getenv("CONFIG_PATH")

    var cfg Config

    if configPath == "" {
        if err := cleanenv.ReadEnv(&cfg); err != nil {
            panic("cannot read config from env: " + err.Error())
        }
        return &cfg
    }

    if _, err := os.Stat(configPath); os.IsNotExist(err) {
        panic("config file does not exist at path: " + configPath)
    }

    if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
        panic("cannot read config: " + err.Error())
    }

    return &cfg
}

func (p PostgresConfig) ConnectionURL() string {
    return fmt.Sprintf("postgresql://%s:%s@%s:%d/%s?sslmode=disable",
        p.User, p.Password, p.Host, p.Port, p.DBName)
}