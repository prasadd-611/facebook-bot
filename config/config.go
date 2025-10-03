package config

import (
	"os"
)

type FacebookConfig struct {
	VerifyToken string `json:"verify_token"`
	AppSecret   string `json:"app_secret"`
	AccessToken string `json:"access_token"`
	PageID      string `json:"page_id"`
	AppID       string `json:"app_id"`
}

func GetFacebookConfig() FacebookConfig {
	return FacebookConfig{
		VerifyToken: getEnv("FACEBOOK_VERIFY_TOKEN", "my_secure_verify_token_456"),
		AppSecret:   getEnv("FACEBOOK_APP_SECRET", "5bbf56f81b645d641e94dc0ee62fa35c"),
		AccessToken: getEnv("FACEBOOK_ACCESS_TOKEN", "EAAMQ6GorKo8BPiQwFM1ZAuN1jt8kUOPsdDTUAyZAa77pVZB7Gymi3afX4ZCrh6eB7OZCdGrN1O0OmT7qzIhCKDmp0eVmZAhrEsTlDsrqGrDgCZAaZCLm7zReDVIVgilOfZCpdBUaOO0sGZBv3ALbjIXwLOeakp91iMnbKZC60CXzuegD6KabAgjnZAuMKA8B1FJu8OShqlEy3EdQwwZDZD"),
		PageID:      getEnv("FACEBOOK_PAGE_ID", "753876694464870"),
		AppID:       getEnv("FACEBOOK_APP_ID", "123456789012345"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}