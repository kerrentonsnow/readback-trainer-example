.PHONY: up down logs test test-api test-coach test-speech test-web db

up:            ## Build and start everything
	docker compose up -d --build

down:          ## Stop everything and keep the data
	docker compose down

logs:          ## Follow logs from every service
	docker compose logs -f

db:            ## Open a SQL prompt
	docker compose exec db psql -U trainer

# Tests run inside containers, so you need no Go, Python or Node on your Mac.
test: test-api test-coach test-speech test-web

test-api:
	docker build -q --target test services/api

test-coach:
	docker build -q --target test services/coach

test-speech:
	docker build -q --target test services/speech

test-web:
	docker build -q --target test web
