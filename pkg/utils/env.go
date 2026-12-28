package utils

import (
	"log"
	"os"
	"strings"
	"sync"

	"github.com/spf13/viper"
)

var configOnce sync.Once

func loadConfig() {
	viper.AddConfigPath(".")
	viper.SetConfigFile(".env")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("error when reading configuration file: %s\n", err)
	}
}

func GetConfig(key string) string {
	if os.Getenv("APP_MODE") == "production" {
		return os.Getenv(key)
	}

	configOnce.Do(loadConfig)

	return viper.GetString(key)
}

func GetConfigList(key string) []string {
	values := make([]string, 0)

	for _, value := range strings.Split(GetConfig(key), ",") {
		value = strings.TrimSpace(value)
		if value != "" {
			values = append(values, value)
		}
	}

	return values
}
