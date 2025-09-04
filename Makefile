APP=order_service

.PHONY:help run up down migrate kafka-topic seed

help:
	@echo "🎯 Доступные команды:"
	@echo "	run - запуск проекта go run ./cmd"
	@echo "	migrate-up - запуск мигратора в режиме UP (накатить)"
	@echo "	migrate-down - запуск мигратора в режиме DOWN (откат)"
	@echo "	up - собираем проект в докере и запускаем"
	@echo "	down - останавливаем докер и все контейнеры и удаляем их"
	@echo "	kafka-topic - вывод списка топиков кафки"
	@echo "	seed - запускаем тестовый продюсер который делает отправку случайных данных по шаблону"

run:
	@go run ./cmd

migrate-up:
	@CONFIG_PATH=./config/config.yaml go run ./cmd/migrate -direction up

migrate-down:
	@CONFIG_PATH=./config/config.yaml go run ./cmd/migrate -direction down

up:
	@cd deploy && docker compose --env-file .env.example up -d --build

down:
	@cd deploy && docker compose down -v

kafka-topic:
	@docker exec -it $$(docker ps -qf "name=broker") \
	bash -lc '/opt/bitnami/kafka/bin/kafka-topics.sh --list --bootstrap-server broker:9092'

seed:
	@go run ./scripts/producer.go
