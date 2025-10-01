package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v2"
)

// ZabbixConfig конфигурация подключения к Zabbix API
type ZabbixConfig struct {
	URL      string `yaml:"url"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Token    string `yaml:"token"`
}

// DatabaseConfig конфигурация подключения к базе данных
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
}

// DiscoveryConfig настройки обнаружения компонентов
type DiscoveryConfig struct {
	UpdateInterval   int      `yaml:"update_interval"`
	ExcludeProcesses []string `yaml:"exclude_processes"`
	ExcludePorts     []int    `yaml:"exclude_ports"`
}

// LoggingConfig настройки логирования
type LoggingConfig struct {
	Level string `yaml:"level"`
	File  string `yaml:"file"`
}

// ExportConfig настройки экспорта
type ExportConfig struct {
	Formats   []string `yaml:"formats"`
	Directory string   `yaml:"directory"`
}

// Config основная структура конфигурации
type Config struct {
	Zabbix    ZabbixConfig    `yaml:"zabbix"`
	Database  DatabaseConfig  `yaml:"database"`
	Discovery DiscoveryConfig `yaml:"discovery"`
	Logging   LoggingConfig   `yaml:"logging"`
	Export    ExportConfig    `yaml:"export"`
}

// Load загружает конфигурацию из файла
func Load(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// InitLogging инициализирует логирование
func InitLogging(cfg LoggingConfig) {
	// Настройка логирования в файл
	if cfg.File != "" {
		file, err := os.OpenFile(cfg.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err == nil {
			log.SetOutput(file)
		}
	}
}