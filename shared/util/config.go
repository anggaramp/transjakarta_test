package util

import (
	"os"

	"gopkg.in/yaml.v3"
)

type DBConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
	Timezone string `yaml:"timezone"`
}

type MQTTConfig struct {
	Broker            string `yaml:"broker"`
	Username          string `yaml:"username"`
	Password          string `yaml:"password"`
	Topic             string `yaml:"topic"`
	ConsumerClientID  string `yaml:"consumer_client_id"`
	PublisherClientID string `yaml:"publisher_client_id"`
}

type RabbitMQConfig struct {
	URI          string `yaml:"uri"`
	Username     string `yaml:"username"`
	Password     string `yaml:"password"`
	Exchange     string `yaml:"exchange"`
	RoutingKey   string `yaml:"routing_key"`
	ExchangeType string `yaml:"exchange_type"`
	Durable      bool   `yaml:"durable"`
}

type Config struct {
	Database DBConfig       `yaml:"database"`
	MQTT     MQTTConfig     `yaml:"mqtt"`
	RabbitMQ RabbitMQConfig `yaml:"rabbitmq"`
}

func LoadConfig(filePath string) (error, *Config) {
	var config *Config

	data, err := os.ReadFile(filePath)
	if err != nil {
		return err, config
	}

	if err := yaml.Unmarshal(data, &config); err != nil {
		return err, config
	}
	return nil, config
}
