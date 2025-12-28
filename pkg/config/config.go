package config

import (
	"strings"

	"github.com/spf13/viper"
)

// LoadConfig loads configuration from path and unmarshals it into the given struct
func LoadConfig(path string, configName string, target interface{}) error {
	viper.AddConfigPath(path)
	viper.SetConfigName(configName)
	viper.SetConfigType("yaml")

	// Read from Environment Variables
	viper.AutomaticEnv()
	// Convert env vars like SERVER_PORT to VIPER as Server.Port
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; ignore error if desired, or return it
			// For now, we might want to return it to ensure strict config
			return err
		}
		return err
	}

	return viper.Unmarshal(target)
}
