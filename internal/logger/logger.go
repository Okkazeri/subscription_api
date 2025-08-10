package logger

import (
	"fmt"
	"os"

	"log/slog"

	"github.com/spf13/viper"
)

type Config struct {
	ENV string `mapstructure:"ENV"`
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

const (
	envLocal = "local"
)

func SetupLogger(path string) error {
	cfg, err := NewConfig(path)
	if err != nil {
		setupFallbackLogger()
		return fmt.Errorf("failed to setup logger: %w", err)
	}

	var log *slog.Logger

	switch cfg.ENV {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelDebug,
				ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
					if a.Key == slog.TimeKey {
						return slog.Attr{
							Key:   "time",
							Value: slog.StringValue(a.Value.Time().Format("2006-01-02 15:04:05")),
						}
					}
					return a
				},
			}),
		)
	default:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelInfo,
			}),
		)
	}

	slog.SetDefault(log)
	return nil
}

func setupFallbackLogger() {
	log := slog.New(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}),
	)
	slog.SetDefault(log)
}
