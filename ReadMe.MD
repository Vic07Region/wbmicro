# Тестовое задание L0 для техно-школы wb

## Демонстрационный сервис с Kafka, Postgres, кешем
### Сервис демонстрирует обработку заказов: получение данных через Kafka, хранение в Postgres и кеширование для быстрого доступа через HTTP.
[Техническое задание](zadanie.md) 

## Общая структура проекта:
```
📁 .
├─ 📁 cmd
│  ├─ 📁 migrate
│  │  └─ 📄 main.go -- точка входа мигратора
│  └─ 📄 main.go  -- точка входа
├─ 📁 config
│  └─ 📄 config.yaml -- конфиги
├─ 📁 deploy
│  └─ 📄 docker-compose.yaml -- конфиги докера
├─ 📁 internal
│  ├─ 📁 app
│  │  └─ 📄 app.go -- сборка всего
│  ├─ 📁 config
│  │  └─ 📄 config.go -- загрузка env/yaml
│  ├─ 📁 entity
│  │  ├─ 📄 event_consumer.go  --интерфейс консьюмера
│  │  ├─ 📄 order.go -- модели 
│  │  └─ 📄 order_repository.go -- интерфейс репозитория постгрес
│  ├─ 📁 http
│  │  ├─ 📄 handler.go -- хендлеры
│  │  ├─ 📄 ui.go -- отдача html
│  │  └─ 📁 web
│  │     └─ 📄 index.html -- веб морда
│  ├─ 📁 migrate
│  │  └─ 📄 migrate.go -- мигратор
│  ├─ 📁 repository
│  │  ├─ 📁 cache
│  │  │  └─ 📄 cache.go  -- кеш с lru
│  │  ├─ 📁 kafka
│  │  │  └─ 📄 consumer.go -- консьюмер кафки
│  │  └─ 📁 postgres
│  │     └─ 📄 repo.go -- работа с бд
│  └─ 📁 service
│     └─ 📄 order_service.go  -- бизнес логика
├─ 📁 migrations
│  ├─ 📄 0001_init.up.sql -- init миграция и схема бд
│  └─ 📄 0001_init.down.sql  
├─ 📁 scripts
├─ └─ 📄 producer.go -- тестовый продюсер для отправки в кафку
├─ 📄 Makefile 
├─ 📄 Dockerfile
├─ 📄 go.mod
├─ 📄 go.sum
├─ 📄 model.json
├─ 📄 zadanie.md
└─ 📄 ReadMe.MD
```

## [Makefile](Makefile) команды
- запуск сервиса локально
```bash
make run
```
- запуск приложения для миграции в режиме UP (накатить)
```bash
make migrate-up
```
- запуск приложения для миграции в режиме DOWN (откат)
```bash
make migrate-down
```
- запуск через Docker Compose
``` bash 
make up
``` 
- остановка и удаление контейнеров
```bash
make down
``` 
- вывод списка топиков Kafka
```bash 
make kafka-topic
```
- отправка тестовых данных в Kafka
``` bash 
make seed
```

## Работа с сервисом
- HTTP GET: `/order/<order_uid>` — получить заказ
- Веб-интерфейс: `/` — открыть UI

## Используемые технологии
- Go 1.24
- Postgres
- Kafka + Zookeeper
- Кеш на основе `container/list`


## Принципы архитектуры
- DDD: entity → repository → service → http

  entity — бизнес-модели, repository — работа с базой/кешем/кафкой, service — бизнес-логика, http — слой взаимодействия с пользователем.
- Транзакционное сохранение данных
- Безопасная обработка некорректных сообщений из Kafka


