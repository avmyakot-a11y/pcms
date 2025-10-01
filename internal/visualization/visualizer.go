package visualization

import (
	"os"
	
	"github.com/neo19537/pcm-zabbix/internal/discovery"
)

// Visualizer визуализатор модели
type Visualizer struct {
}

// NewVisualizer создает новый визуализатор
func NewVisualizer() *Visualizer {
	return &Visualizer{}
}

// Create создает визуализацию PCM модели в виде HTML файла
func (v *Visualizer) Create(model *discovery.PCMModel, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	// Создание HTML страницы с визуализацией
	html := v.generateHTML(model)
	_, err = file.WriteString(html)
	
	return err
}

// generateHTML генерирует HTML код для визуализации
func (v *Visualizer) generateHTML(model *discovery.PCMModel) string {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>PCM Model Visualization</title>
    <script src="https://d3js.org/d3.v7.min.js"></script>
    <style>
        body {
            font-family: Arial, sans-serif;
        }
        .node {
            stroke: #fff;
            stroke-width: 1.5px;
        }
        .link {
            stroke: #999;
            stroke-opacity: 0.6;
        }
        .host { fill: #ff7f0e; }
        .application { fill: #2ca02c; }
        .service { fill: #1f77b4; }
    </style>
</head>
<body>
    <h1>PCM Model Visualization</h1>
    <div id="visualization"></div>
    
    <script>
        // Данные модели (будут заполнены реальными данными)
        const data = {
            nodes: [
`

	// Добавление узлов
	for _, component := range model.Components {
		node := `                { id: "` + component.ID + `", name: "` + component.Name + `", type: "` + component.Type + `" },
`
		html += node
	}

	html += `            ],
            links: [
`

	// TODO: Добавление связей
	// Временно добавим несколько примеров связей
	html += `                // Связи будут добавлены на основе данных модели
            ]
        };

        // Настройка SVG
        const width = 1200;
        const height = 800;
        
        const svg = d3.select("#visualization")
            .append("svg")
            .attr("width", width)
            .attr("height", height);
        
        // Создание силовой симуляции
        const simulation = d3.forceSimulation(data.nodes)
            .force("link", d3.forceLink(data.links).id(d => d.id).distance(100))
            .force("charge", d3.forceManyBody().strength(-300))
            .force("center", d3.forceCenter(width / 2, height / 2));
        
        // Создание связей
        const link = svg.append("g")
            .attr("class", "links")
            .selectAll("line")
            .data(data.links)
            .enter()
            .append("line")
            .attr("class", "link");
        
        // Создание узлов
        const node = svg.append("g")
            .attr("class", "nodes")
            .selectAll("circle")
            .data(data.nodes)
            .enter()
            .append("circle")
            .attr("class", d => "node " + d.type)
            .attr("r", 10)
            .call(d3.drag()
                .on("start", dragstarted)
                .on("drag", dragged)
                .on("end", dragended));
        
        // Добавление меток
        const text = svg.append("g")
            .attr("class", "labels")
            .selectAll("text")
            .data(data.nodes)
            .enter()
            .append("text")
            .text(d => d.name)
            .attr("font-size", 12)
            .attr("dx", 12)
            .attr("dy", 4);
        
        // Обновление позиций узлов и связей
        simulation.on("tick", () => {
            link
                .attr("x1", d => d.source.x)
                .attr("y1", d => d.source.y)
                .attr("x2", d => d.target.x)
                .attr("y2", d => d.target.y);
            
            node
                .attr("cx", d => d.x)
                .attr("cy", d => d.y);
            
            text
                .attr("x", d => d.x)
                .attr("y", d => d.y);
        });
        
        // Функции для перетаскивания
        function dragstarted(d) {
            if (!d3.event.active) simulation.alphaTarget(0.3).restart();
            d.fx = d.x;
            d.fy = d.y;
        }
        
        function dragged(d) {
            d.fx = d3.event.x;
            d.fy = d3.event.y;
        }
        
        function dragended(d) {
            if (!d3.event.active) simulation.alphaTarget(0);
            d.fx = null;
            d.fy = null;
        }
    </script>
</body>
</html>`

	return html
}