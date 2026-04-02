package config

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	AppName          string        `mapstructure:"APP_NAME"`
	AppPort          string        `mapstructure:"APP_PORT"`
	AppEnv           string        `mapstructure:"APP_ENV"`
	JWTSecretKey     string        `mapstructure:"JWT_SECRET_KEY"`
	PostgresHost     string        `mapstructure:"POSTGRES_HOST"`
	PostgresPort     string        `mapstructure:"POSTGRES_PORT"`
	PostgresUser     string        `mapstructure:"POSTGRES_USER"`
	PostgresPassword string        `mapstructure:"POSTGRES_PASSWORD"`
	PostgresDB       string        `mapstructure:"POSTGRES_DB"`
	RedisHost        string        `mapstructure:"REDIS_HOST"`
	RedisPort        string        `mapstructure:"REDIS_PORT"`
	RedisPassword    string        `mapstructure:"REDIS_PASSWORD"`
	RedisDB          int           `mapstructure:"REDIS_DB"`
	RedisTTL         time.Duration `mapstructure:"REDIS_TTL"`
	BrevoAPIKey      string        `mapstructure:"BREVO_API_KEY"`
	EmailFrom        string        `mapstructure:"EMAIL_FROM"`
	// Observability
	JaegerURL       string `mapstructure:"JAEGER_URL"`
	MetricsEnabled  bool   `mapstructure:"METRICS_ENABLED"`
	MetricsUser     string `mapstructure:"METRICS_USER"`
	MetricsPassword string `mapstructure:"METRICS_PASSWORD"`
}

func Load() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// Set Defaults
	viper.SetDefault("APP_NAME", "Tedoo.ai")
	viper.SetDefault("APP_PORT", ":8080")
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("POSTGRES_HOST", "localhost")
	viper.SetDefault("POSTGRES_PORT", "5432")
	viper.SetDefault("REDIS_TTL", 60*time.Second)
	viper.SetDefault("EMAIL_FROM", "no-reply@tedoo.ai")
	viper.SetDefault("JAEGER_URL", "")
	viper.SetDefault("METRICS_ENABLED", true)
	viper.SetDefault("METRICS_USER", "prometheus")
	viper.SetDefault("METRICS_PASSWORD", "")

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("⚠️ Config file not found, using environment variables: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("❌ Unable to decode into struct: %v", err)
	}

	return &cfg
}
