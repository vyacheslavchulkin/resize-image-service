package config

import (
	"os"
	"strconv"
)

type Config struct {
	CacheSizeMB int
	MaxHeight   int
	MaxWidth    int
	Preview     ImageDimension
	Port        string
	StorageDir  string
	Thumbnail   ImageDimension
}

type ImageDimension struct {
	H int
	W int
}

func Load() *Config {
	cfg := &Config{
		CacheSizeMB: getIntEnvOrDefault("CACHE_SIZE_MB", 1024),
		MaxHeight:   getIntEnvOrDefault("MAX_HEIGHT", 3000),
		MaxWidth:    getIntEnvOrDefault("MAX_WIDTH", 1000),
		Preview: ImageDimension{
			H: getIntEnvOrDefault("PREVIEW_HEIGHT", 500),
			W: getIntEnvOrDefault("PREVIEW_WIDTH", 500),
		},
		Port:       getEnvOrDefault("PORT", "8080"),
		StorageDir: getEnvOrDefault("STORAGE_DIR", "./storage"),
		Thumbnail: ImageDimension{
			H: getIntEnvOrDefault("THUMBNAIL_HEIGHT", 147),
			W: getIntEnvOrDefault("THUMBNAIL_WIDTH", 200),
		},
	}

	return cfg
}

func getEnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getIntEnvOrDefault(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}
