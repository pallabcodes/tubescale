package config

import "github.com/tubescale/pkg/logger"

type Config struct {
	Server ServerConfig  `mapstructure:"server"`
	Logger logger.Config `mapstructure:"logger"`
	JWT    JWTConfig     `mapstructure:"jwt"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // debug, release
}

type JWTConfig struct {
	Secret string `mapstructure:"secret"`
}
