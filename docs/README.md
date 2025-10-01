# Документация PCM Zabbix

## Обзор

PCM Zabbix - это автоматизированное решение для построения модели PCM (Модель Взаимосвязи Компонентов) на основе данных от агентов Zabbix. Решение помогает командам эксплуатации быстрее обнаруживать инциденты, анализировать воздействие и сокращать время восстановления сервисов.

## Архитектура

Решение состоит из следующих компонентов:

### 1. Сборщик данных (Collector)
Отвечает за получение информации от:
- Zabbix API
- Базы данных Zabbix (опционально)

Собирает данные о:
- Хостах (серверах)
- Процессах
- Открытых портах
- Сетевых соединениях
- Метриках производительности

### 2. Анализатор связей (Analyzer)
Анализирует собранные данные и строит PCM модель, определяя:
- Связи "Хост — Приложение"
- Связи "Приложение — Приложение"
- Группировку в бизнес-сервисы

### 3. Генератор шаблонов (Generator)
Создает готовые шаблоны Zabbix:
- Шаблон "PCM Discovery" для автоматического обнаружения компонентов
- Шаблон "PCM Network Mapping" для мониторинга сетевых связей

### 4. Визуализатор (Visualizer)
Создает интерактивное представление PCM модели в виде графа.

### 5. Экспортер (Exporter)
Преобразует модель в стандартные форматы:
- JSON
- GraphML

## Установка

### Требования

- Go 1.21 или выше (для сборки из исходных кодов)
- Docker и Docker Compose (для запуска в контейнерах)
- Доступ к Zabbix API
- (Опционально) Доступ к базе данных Zabbix

### Вариант 1: Сборка из исходных кодов

```bash
# Клонирование репозитория
git clone https://github.com/neo19537/pcm-zabbix.git

# Переход в каталог проекта
cd pcm-zabbix

# Сборка проекта
go build -o pcm-zabbix cmd/main.go
```

### Вариант 2: Использование Docker

```bash
# Клонирование репозитория
git clone https://github.com/neo19537/pcm-zabbix.git

# Переход в каталог проекта
cd pcm-zabbix

# Сборка Docker образа
docker build -t pcm-zabbix .

# Запуск контейнера
docker run --rm \
  -v $(pwd)/configs:/app/configs:ro \
  -v $(pwd)/exports:/app/exports:rw \
  pcm-zabbix
```

### Вариант 3: Использование Docker Compose

```bash
# Клонирование репозитория
git clone https://github.com/neo19537/pcm-zabbix.git

# Переход в каталог проекта
cd pcm-zabbix

# Создание файла docker-compose.override.yml из примера
cp docker-compose.override.yml.example docker-compose.override.yml

# Редактирование файла docker-compose.override.yml с вашими настройками
# nano docker-compose.override.yml

# Запуск сервисов
docker-compose up
```

## Конфигурация

### Основной конфигурационный файл

Файл `configs/config.yaml` содержит основные настройки:

```yaml
# Параметры подключения к Zabbix API
zabbix:
  url: "https://zabbix.example.com/api_jsonrpc.php"
  username: "pcm-user"
  password: "secure-password"
  token: "api-token"

# Параметры подключения к базе данных Zabbix (опционально)
database:
  host: "localhost"
  port: 5432
  username: "zabbix"
  password: "zabbix"
  dbname: "zabbix"

# Настройки обнаружения компонентов
discovery:
  # Интервал обновления PCM модели (в часах)
  update_interval: 24
  
  # Системные процессы, которые не нужно учитывать
  exclude_processes:
    - "systemd"
    - "sshd"
    - "cron"
    - "rsyslogd"
  
  # Системные порты, которые не нужно учитывать
  exclude_ports:
    - 22
    - 53

# Настройки логирования
logging:
  level: "info"
  file: "pcm-zabbix.log"

# Настройки экспорта
export:
  formats:
    - "json"
    - "graphml"
  directory: "./exports"
```

### Конфигурация сервисов

Файл `configs/services.yaml` используется для ручного сопоставления групп хостов/приложений с бизнес-сервисами:

```yaml
services:
  WebPortal:
    description: "Веб-портал компании"
    hosts:
      - "web-frontend-*"
      - "web-lb-*"
    apps:
      - "nginx"
      - "apache"
```

### Конфигурация Docker

Файл `docker-compose.yml` определяет сервисы приложения:

```yaml
version: '3.8'

services:
  pcm-zabbix:
    build: .
    container_name: pcm-zabbix
    restart: unless-stopped
    volumes:
      - ./configs:/app/configs:ro
      - ./templates:/app/templates:rw
      - ./exports:/app/exports:rw
    environment:
      - ZABBIX_URL=${ZABBIX_URL}
      - ZABBIX_USERNAME=${ZABBIX_USERNAME}
      - ZABBIX_PASSWORD=${ZABBIX_PASSWORD}
      - ZABBIX_TOKEN=${ZABBIX_TOKEN}
    command: ["/app/pcm-zabbix"]
    networks:
      - pcm-network

networks:
  pcm-network:
    driver: bridge
```

Для локальной разработки можно использовать `docker-compose.override.yml`:

```bash
# Создание файла из примера
cp docker-compose.override.yml.example docker-compose.override.yml

# Редактирование файла с вашими настройками
nano docker-compose.override.yml
```

## Использование

### Запуск приложения

#### С использованием Docker Compose (рекомендуется)

```bash
# Запуск в фоновом режиме
docker-compose up -d

# Просмотр логов
docker-compose logs -f

# Остановка сервисов
docker-compose down
```

#### С использованием Docker

```bash
# Запуск с параметрами
docker run --rm \
  -v $(pwd)/configs:/app/configs:ro \
  -v $(pwd)/exports:/app/exports:rw \
  -e ZABBIX_URL=https://your-zabbix-instance.com/api_jsonrpc.php \
  -e ZABBIX_USERNAME=your-username \
  -e ZABBIX_PASSWORD=your-password \
  -e ZABBIX_TOKEN=your-api-token \
  pcm-zabbix
```

#### Из командной строки (после сборки)

```bash
./pcm-zabbix
```

При запуске приложение выполнит следующие шаги:

1. Загрузит конфигурацию
2. Соберет данные от Zabbix
3. Построит PCM модель
4. Сгенерирует шаблоны Zabbix
5. Создаст визуализацию модели
6. Экспортирует модель в указанные форматы

### Результаты работы

После выполнения приложение создаст следующие файлы:

- `templates/pcm_discovery_template.xml` - Шаблон для автоматического обнаружения компонентов
- `templates/pcm_network_template.xml` - Шаблон для мониторинга сетевых связей
- `docs/visualization.html` - Интерактивная визуализация PCM модели
- `exports/pcm_model.json` - Модель в формате JSON
- `exports/pcm_model.graphml` - Модель в формате GraphML

## Интеграция с Zabbix

### Импорт шаблонов

Сгенерированные шаблоны можно импортировать в Zabbix через веб-интерфейс:

1. Перейдите в раздел "Configuration" → "Templates"
2. Нажмите "Import"
3. Выберите файл шаблона XML
4. Нажмите "Import"

### Применение шаблонов к хостам

После импорта шаблоны можно применить к хостам:

1. Перейдите в раздел "Configuration" → "Hosts"
2. Выберите хост
3. Перейдите на вкладку "Templates"
4. Добавьте нужные шаблоны PCM
5. Нажмите "Update"

## Разработка

### Структура проекта

```
pcm-zabbix/
├── cmd/                 # Точка входа в приложение
├── configs/             # Конфигурационные файлы
├── docs/                # Документация
├── internal/            # Внутренние пакеты
│   ├── config/          # Работа с конфигурацией
│   ├── discovery/       # Сбор данных и анализ связей
│   ├── export/          # Экспорт модели
│   ├── generator/       # Генерация шаблонов
│   └── visualization/   # Визуализация модели
├── pkg/                 # Переиспользуемые пакеты
├── templates/           # Сгенерированные шаблоны
├── Dockerfile           # Docker файл для сборки образа
├── docker-compose.yml   # Docker Compose конфигурация
└── go.mod               # Модуль Go
```

### Разработка с Docker

Для удобства разработки можно использовать следующие команды:

```bash
# Сборка образа
docker-compose build

# Запуск контейнера в интерактивном режиме
docker-compose run --rm pcm-zabbix sh

# Просмотр логов
docker-compose logs -f pcm-zabbix

# Пересборка и перезапуск сервиса
docker-compose up -d --build pcm-zabbix
```

### Расширение функциональности

Для добавления новой функциональности:

1. Создайте новый пакет в `internal/` (если необходимо)
2. Реализуйте требуемую логику
3. Добавьте вызов в `cmd/main.go`
4. Обновите документацию

## Безопасность

- Не храните учетные данные в коде
- Используйте защищенное хранилище для API токенов
- Ограничьте права доступа к конфигурационным файлам
- Регулярно обновляйте зависимости
- При использовании Docker, используйте минимальные образы и непривилегированные пользователи

## Производительность

- Используйте bulk-запросы к API где это возможно
- Кэшируйте результаты сбора данных
- Ограничьте частоту обновления PCM модели
- Мониторьте использование ресурсов приложения
- При использовании Docker, ограничьте использование ресурсов контейнерами

## Лицензия

MIT