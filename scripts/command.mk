.PHONY: generate-api up down cov

generate-api:
	bash ./scripts/generate.sh

up:
	docker compose up --build -d

down:
	docker compose down

cov:
	powershell -NoProfile -ExecutionPolicy Bypass -File ./scripts/test-coverage.ps1
