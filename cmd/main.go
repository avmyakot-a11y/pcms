package main

import (
	"fmt"
	"log"
	"os"

	"github.com/neo19537/pcm-zabbix/internal/config"
	"github.com/neo19537/pcm-zabbix/internal/discovery"
	"github.com/neo19537/pcm-zabbix/internal/export"
	"github.com/neo19537/pcm-zabbix/internal/generator"
	"github.com/neo19537/pcm-zabbix/internal/visualization"
)

func main() {
	fmt.Println("PCM Zabbix - Автоматизированное решение для построения модели PCM")
	fmt.Println("==================================================================")

	// Загрузка конфигурации
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Инициализация логирования
	config.InitLogging(cfg.Logging)

	// Создание сборщика данных
	collector, err := discovery.NewCollector(cfg.Zabbix, cfg.Database)
	if err != nil {
		log.Fatalf("Ошибка создания сборщика данных: %v", err)
	}

	// Сбор данных
	fmt.Println("Сбор данных от Zabbix...")
	data, err := collector.Collect()
	if err != nil {
		log.Fatalf("Ошибка сбора данных: %v", err)
	}

	// Анализ связей
	fmt.Println("Анализ связей между компонентами...")
	analyzer := discovery.NewAnalyzer(cfg.Discovery)
	model := analyzer.Analyze(data)

	// Генерация шаблонов Zabbix
	fmt.Println("Генерация шаблонов Zabbix...")
	generator := generator.NewTemplateGenerator()
	templates, err := generator.Generate(model)
	if err != nil {
		log.Fatalf("Ошибка генерации шаблонов: %v", err)
	}

	// Сохранение шаблонов
	err = generator.SaveTemplates(templates, "templates/")
	if err != nil {
		log.Fatalf("Ошибка сохранения шаблонов: %v", err)
	}

	// Визуализация модели
	fmt.Println("Создание визуализации модели...")
	visualizer := visualization.NewVisualizer()
	err = visualizer.Create(model, "docs/visualization.html")
	if err != nil {
		log.Fatalf("Ошибка создания визуализации: %v", err)
	}

	// Экспорт модели
	fmt.Println("Экспорт модели...")
	exporter := export.NewExporter(cfg.Export)
	err = exporter.Export(model)
	if err != nil {
		log.Fatalf("Ошибка экспорта модели: %v", err)
	}

	fmt.Println("Процесс завершен успешно!")
	fmt.Printf("Сгенерированные шаблоны сохранены в: templates/
")
	fmt.Printf("Визуализация модели сохранена в: docs/visualization.html
")
	fmt.Printf("Экспортированная модель сохранена в: %s
", cfg.Export.Directory)
}