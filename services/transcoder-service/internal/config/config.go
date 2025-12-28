package config

import "github.com/tubescale/pkg/logger"

type Config struct {
	Logger logger.Config `mapstructure:"logger"`
	Kafka  KafkaConfig   `mapstructure:"kafka"`
	Minio  MinioConfig   `mapstructure:"minio"`
}

type KafkaConfig struct {
	Brokers      []string `mapstructure:"brokers"`
	ConsumeTopic string   `mapstructure:"consume_topic"`
	ProduceTopic string   `mapstructure:"produce_topic"`
	GroupID      string   `mapstructure:"group_id"`
}

type MinioConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"accesskey"`
	SecretKey string `mapstructure:"secretkey"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"usessl"`
}
