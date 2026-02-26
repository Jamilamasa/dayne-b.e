package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Port           string
	Env            string
	AllowedOrigins []string

	DatabaseURL string
	AutoMigrate bool

	BrevoAPIKey      string
	BrevoSenderEmail string
	BrevoSenderName  string

	CronSecret string

	WebBaseURL string

	R2AccountID           string
	R2AccessKeyID         string
	R2SecretAccessKey     string
	R2Bucket              string
	PresignExpiresSeconds int
}

func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()

	viper.SetDefault("PORT", "8080")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("AUTO_MIGRATE", true)
	viper.SetDefault("WEB_BASE_URL", "http://localhost:3000")
	viper.SetDefault("PRESIGN_EXPIRES_SECONDS", 900)

	originsStr := viper.GetString("ALLOWED_ORIGINS")
	origins := make([]string, 0)
	if originsStr != "" {
		for _, origin := range strings.Split(originsStr, ",") {
			trimmed := strings.TrimSpace(origin)
			if trimmed != "" {
				origins = append(origins, trimmed)
			}
		}
	}

	cfg := &Config{
		Port:           viper.GetString("PORT"),
		Env:            strings.ToLower(viper.GetString("ENV")),
		AllowedOrigins: origins,
		DatabaseURL:    viper.GetString("DATABASE_URL"),
		AutoMigrate:    viper.GetBool("AUTO_MIGRATE"),

		BrevoAPIKey:      strings.TrimSpace(viper.GetString("BREVO_API_KEY")),
		BrevoSenderEmail: strings.TrimSpace(viper.GetString("BREVO_SENDER_EMAIL")),
		BrevoSenderName:  strings.TrimSpace(viper.GetString("BREVO_SENDER_NAME")),

		CronSecret: strings.TrimSpace(viper.GetString("CRON_SECRET")),

		WebBaseURL: strings.TrimRight(strings.TrimSpace(viper.GetString("WEB_BASE_URL")), "/"),

		R2AccountID:           strings.TrimSpace(viper.GetString("R2_ACCOUNT_ID")),
		R2AccessKeyID:         strings.TrimSpace(viper.GetString("R2_ACCESS_KEY_ID")),
		R2SecretAccessKey:     strings.TrimSpace(viper.GetString("R2_SECRET_ACCESS_KEY")),
		R2Bucket:              strings.TrimSpace(viper.GetString("R2_BUCKET")),
		PresignExpiresSeconds: viper.GetInt("PRESIGN_EXPIRES_SECONDS"),
	}

	if cfg.BrevoSenderName == "" {
		cfg.BrevoSenderName = "Dayne Debt Tracker"
	}

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

func (c *Config) BrevoEnabled() bool {
	return c.BrevoAPIKey != "" && c.BrevoSenderEmail != ""
}

func (c *Config) R2Enabled() bool {
	return c.R2AccountID != "" && c.R2AccessKeyID != "" && c.R2SecretAccessKey != "" && c.R2Bucket != ""
}

func (c *Config) PresignTTL() time.Duration {
	return time.Duration(c.PresignExpiresSeconds) * time.Second
}

func validate(cfg *Config) error {
	errs := make([]string, 0)
	if cfg.Port == "" {
		errs = append(errs, "PORT is required")
	}
	if cfg.DatabaseURL == "" {
		errs = append(errs, "DATABASE_URL is required")
	}
	if cfg.PresignExpiresSeconds <= 0 {
		errs = append(errs, "PRESIGN_EXPIRES_SECONDS must be > 0")
	}
	if cfg.IsProduction() && len(cfg.AllowedOrigins) == 0 {
		errs = append(errs, "ALLOWED_ORIGINS is required in production")
	}
	if len(errs) > 0 {
		return fmt.Errorf("config validation failed: %s", strings.Join(errs, "; "))
	}
	return nil
}
