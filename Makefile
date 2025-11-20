build:
	docker compose -f docker-compose.yml build

up:
	docker compose -f docker-compose.yml up -d

start:
	docker compose -f docker-compose.yml start

down:
	docker compose -f docker-compose.yml down

stop:
	docker compose -f docker-compose.yml stop

restart:
	docker compose -f docker-compose.yml stop
	docker compose -f docker-compose.yml up -d

logs-redis:
	docker compose -f docker-compose.yml logs -f redis

logs-app:
	docker compose -f docker-compose.yml logs -f app

ps:
	docker compose -f docker-compose.yml ps

.PHONY: build up start down stop restart logs-redis logs-app ps 