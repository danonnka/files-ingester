package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

func Load() *Config {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		log.Printf("⚠️  Не удалось прочитать config.yaml: %v\n", err)
		log.Println("🔧 Использую конфигурацию по умолчанию")
		return defaultConfig()
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		log.Printf("⚠️  Ошибка при парсинге config.yaml: %v\n", err)
		log.Println("🔧 Использую конфигурацию по умолчанию")
		return defaultConfig()
	}

	fmt.Println("✅ Конфигурация успешно загружена из config.yaml")
	return &cfg
}

// defaultConfig возвращает конфигурацию по умолчанию
func defaultConfig() *Config {
	return &Config{
		Orchestrator: OrchestratorConfig{
			KafkaAddr:  "localhost:9092",
			ServerAddr: ":8089",
		},
		FileAdapter: FileAdapterConfig{
			Dir:      "./data",
			Endpoint: "http://localhost:8089",
		},
		Generator: GeneratorConfig{
			Dir:          "./data",
			Count:        2,
			TimeReCreate: 2 * time.Second,
		},
	}
}

type Config struct {
	Orchestrator OrchestratorConfig `yaml:"orchestrator"`
	FileAdapter  FileAdapterConfig  `yaml:"file_adapter"`
	Generator    GeneratorConfig    `yaml:"generator"`
}

type OrchestratorConfig struct {
	KafkaAddr  string `yaml:"kafka_addr"`
	ServerAddr string `yaml:"server_addr"`
}

type FileAdapterConfig struct {
	Dir      string `yaml:"dir"`
	Endpoint string `yaml:"endpoint"`
}

type GeneratorConfig struct {
	Dir          string        `yaml:"dir"`
	Count        int           `yaml:"count"`
	TimeReCreate time.Duration `yaml:"time_re_create"`
}
