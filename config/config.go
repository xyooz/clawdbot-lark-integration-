package config

import (
    "os"
)

type Config struct {
    AppID           string
    AppSecret       string
    VerificationToken string
    EncryptKey      string
    Port            string
    ClawdbotAPIURL  string
    ClawdbotAPIKey  string
    AllowedIPs      []string
    RateLimit       int
}

func LoadConfig() *Config {
    return &Config{
        AppID:           getEnv("APP_ID", ""),
        AppSecret:       getEnv("APP_SECRET", ""),
        VerificationToken: getEnv("VERIFICATION_TOKEN", ""),
        EncryptKey:      getEnv("ENCRYPT_KEY", ""),
        Port:            getEnv("PORT", "3000"),
        ClawdbotAPIURL:  getEnv("CLAWDBOT_API_URL", "http://localhost:18789/api/chat"),
        ClawdbotAPIKey:  getEnv("CLAWDBOT_API_KEY", "default_key"),
        AllowedIPs:      []string{"127.0.0.1", "::1"},
        RateLimit:       100,
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}