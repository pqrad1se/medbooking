package config

import "os"

type Config struct {
	AppName  string
	Version  string
	Env      string
	HTTPPort string
}

func Load() (*Config, error) {
	_ = loadDotEnv(".env")

	return &Config{
		AppName:  getEnv("APP_NAME", "MedBooking API"),
		Version:  getEnv("APP_VERSION", "1.0.0"),
		Env:      getEnv("APP_ENV", "development"),
		HTTPPort: getEnv("HTTP_PORT", "8080"),
	}, nil
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
