package export

import (
	"encoding/json"
	"os"
	
	"github.com/neo19537/pcm-zabbix/internal/config"
	"github.com/neo19537/pcm-zabbix/internal/discovery"
)

// Exporter экспортер модели
type Exporter struct {
	config config.ExportConfig
}

// NewExporter создает новый экспортер
func NewExporter(cfg config.ExportConfig) *Exporter {
	return &Exporter{
		config: cfg,
	}
}

// Export экспортирует PCM модель в различные форматы
func (e *Exporter) Export(model *discovery.PCMModel) error {
	// Создание директории для экспорта если она не существует
	err := os.MkdirAll(e.config.Directory, 0755)
	if err != nil {
		return err
	}
	
	// Экспорт в форматы, указанные в конфигурации
	for _, format := range e.config.Formats {
		switch format {
		case "json":
			err = e.exportToJSON(model)
			if err != nil {
				return err
			}
		case "graphml":
			err = e.exportToGraphML(model)
			if err != nil {
				return err
			}
		}
	}
	
	return nil
}

// exportToJSON экспортирует модель в формат JSON
func (e *Exporter) exportToJSON(model *discovery.PCMModel) error {
	filename := e.config.Directory + "/pcm_model.json"
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	
	return encoder.Encode(model)
}

// exportToGraphML экспортирует модель в формат GraphML
func (e *Exporter) exportToGraphML(model *discovery.PCMModel) error {
	filename := e.config.Directory + "/pcm_model.graphml"
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	// Создание базовой структуры GraphML
	_, err = file.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<graphml xmlns="http://graphml.graphdrawing.org/xmlns"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://graphml.graphdrawing.org/xmlns
         http://graphml.graphdrawing.org/xmlns/1.0/graphml.xsd">
  <graph id="PCM" edgedefault="directed">
`)
	if err != nil {
		return err
	}
	
	// Добавление узлов
	for _, component := range model.Components {
		node := `    <node id="` + component.ID + `">
      <data key="type">` + component.Type + `</data>
      <data key="name">` + component.Name + `</data>
    </node>
`
		_, err = file.WriteString(node)
		if err != nil {
			return err
		}
	}
	
	// TODO: Добавление ребер (связей между компонентами)
	
	// Закрытие тегов
	_, err = file.WriteString(`  </graph>
</graphml>`)
	if err != nil {
		return err
	}
	
	return nil
}