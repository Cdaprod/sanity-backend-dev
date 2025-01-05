// Main application configuration
// config/config.go

package config

import (
    "os"
    "github.com/spf13/viper"
)

type Config struct {
    GithubToken        string
    GithubUsername     string
    SanityProjectID    string
    SanityDataset      string
    SanityToken        string
    Port               string
    CacheExpiration    int
    SyncInterval       int
}

func Load() (*Config, error) {
    viper.SetDefault("PORT", "8080")
    viper.SetDefault("CACHE_EXPIRATION", 3600)
    viper.SetDefault("SYNC_INTERVAL", 3600)
    
    viper.AutomaticEnv()
    
    return &Config{
        GithubToken:     os.Getenv("GITHUB_TOKEN"),
        GithubUsername:  os.Getenv("GITHUB_USERNAME"),
        SanityProjectID: os.Getenv("SANITY_PROJECT_ID"),
        SanityDataset:   os.Getenv("SANITY_DATASET"),
        SanityToken:     os.Getenv("SANITY_TOKEN"),
        Port:            viper.GetString("PORT"),
        CacheExpiration: viper.GetInt("CACHE_EXPIRATION"),
        SyncInterval:    viper.GetInt("SYNC_INTERVAL"),
    }, nil
}
