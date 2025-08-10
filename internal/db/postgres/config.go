package postgres

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	DB_NAME  string `mapstructure:"PG_NAME"`
	USER     string `mapstructure:"PG_USER"`
	PASSWORD string `mapstructure:"PG_PASSWORD"`
	DB_HOST  string `mapstructure:"PG_HOST"`
	DB_PORT  string `mapstructure:"PG_PORT"`
}

func NewConfig(path string) (Config, error) {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		return Config{}, fmt.Errorf("cannot read config from %s: %w", path, err)
	}
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("cannot unmarshal config: %w", err)
	}
	return cfg, nil
}
