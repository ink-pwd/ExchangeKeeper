package config

import "github.com/ilyakaznacheev/cleanenv"

type Config struct {
	Addr string `env:"ADDR" env-default:"0.0.0.0:8080"`
	Port string `env:"PORT" env-default:":8080"`
}

func Load() (*Config, error) {
	var cfg Config

	return &cfg, cleanenv.ReadConfig(".env", &cfg)
}
