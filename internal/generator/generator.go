package generator

import (
	"encoding/xml"
	"os"
	
	"github.com/neo19537/pcm-zabbix/internal/discovery"
)

// ZabbixTemplate шаблон Zabbix
type ZabbixTemplate struct {
	XMLName xml.Name `xml:"zabbix_export"`
	Version string   `xml:"version,attr"`
	Templates []Template `xml:"templates>template"`
}

// Template шаблон
type Template struct {
	Name        string      `xml:"name"`
	Groups      []Group     `xml:"groups>group"`
	DiscoveryRules []DiscoveryRule `xml:"discovery_rules>discovery_rule"`
}

// Group группа
type Group struct {
	Name string `xml:"name"`
}

// DiscoveryRule правило обнаружения
type DiscoveryRule struct {
	Name     string        `xml:"name"`
	Key      string        `xml:"key"`
	ItemPrototypes []ItemPrototype `xml:"item_prototypes>item_prototype"`
}

// ItemPrototype прототип элемента данных
type ItemPrototype struct {
	Name string `xml:"name"`
	Key  string `xml:"key"`
	Type string `xml:"type"`
}

// TemplateGenerator генератор шаблонов
type TemplateGenerator struct {
}

// NewTemplateGenerator создает новый генератор шаблонов
func NewTemplateGenerator() *TemplateGenerator {
	return &TemplateGenerator{}
}

// Generate генерирует шаблоны Zabbix на основе PCM модели
func (tg *TemplateGenerator) Generate(model *discovery.PCMModel) ([]ZabbixTemplate, error) {
	templates := []ZabbixTemplate{}
	
	// Генерация шаблона PCM Discovery
	discoveryTemplate := tg.generateDiscoveryTemplate()
	templates = append(templates, discoveryTemplate)
	
	// Генерация шаблона PCM Network Mapping
	networkTemplate := tg.generateNetworkTemplate()
	templates = append(templates, networkTemplate)
	
	return templates, nil
}

// generateDiscoveryTemplate генерирует шаблон PCM Discovery
func (tg *TemplateGenerator) generateDiscoveryTemplate() ZabbixTemplate {
	template := ZabbixTemplate{
		Version: "5.0",
		Templates: []Template{
			{
				Name: "PCM Discovery",
				Groups: []Group{
					{Name: "PCM"},
				},
				DiscoveryRules: []DiscoveryRule{
					{
						Name: "Process Discovery",
						Key:  "proc.discovery",
						ItemPrototypes: []ItemPrototype{
							{
								Name: "Process {#PROC.NAME} CMD Line",
								Key:  "proc.cmdline[{#PROC.NAME}]",
								Type: "ZABBIX_ACTIVE",
							},
							{
								Name: "Process {#PROC.NAME} Memory Usage",
								Key:  "proc.mem[{#PROC.NAME}]",
								Type: "ZABBIX_ACTIVE",
							},
						},
					},
					{
						Name: "Port Discovery",
						Key:  "net.tcp.listen.discovery",
						ItemPrototypes: []ItemPrototype{
							{
								Name: "Port {#TCP.PORT} Status",
								Key:  "net.tcp.listen[{#TCP.PORT}]",
								Type: "ZABBIX_ACTIVE",
							},
						},
					},
				},
			},
		},
	}
	
	return template
}

// generateNetworkTemplate генерирует шаблон PCM Network Mapping
func (tg *TemplateGenerator) generateNetworkTemplate() ZabbixTemplate {
	template := ZabbixTemplate{
		Version: "5.0",
		Templates: []Template{
			{
				Name: "PCM Network Mapping",
				Groups: []Group{
					{Name: "PCM"},
				},
				DiscoveryRules: []DiscoveryRule{
					{
						Name: "TCP Connection Discovery",
						Key:  "net.tcp.conn.discovery",
						ItemPrototypes: []ItemPrototype{
							{
								Name: "Connection to {#TCP.REMOTE.IP}:{#TCP.REMOTE.PORT}",
								Key:  "net.tcp.port[{#TCP.REMOTE.IP},{#TCP.REMOTE.PORT}]",
								Type: "ZABBIX_ACTIVE",
							},
						},
					},
				},
			},
		},
	}
	
	return template
}

// SaveTemplates сохраняет шаблоны в файлы
func (tg *TemplateGenerator) SaveTemplates(templates []ZabbixTemplate, directory string) error {
	for i, template := range templates {
		filename := ""
		switch i {
		case 0:
			filename = directory + "pcm_discovery_template.xml"
		case 1:
			filename = directory + "pcm_network_template.xml"
		}
		
		file, err := os.Create(filename)
		if err != nil {
			return err
		}
		defer file.Close()
		
		encoder := xml.NewEncoder(file)
		encoder.Indent("", "  ")
		err = encoder.Encode(template)
		if err != nil {
			return err
		}
	}
	
	return nil
}