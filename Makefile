.PHONY: help run build test tidy fmt vet lint generate clean docker-up docker-down docker-logs tag-check contract-sync db-prepare db-up db-down db-reset parity-baseline parity-check parity-strict parity-selftest

help: ## Muestra esta ayuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

run: ## Arranca la API Go en modo desarrollo
	go run ./cmd/api

build: ## Compila el binario en bin/api
	go build -o bin/api ./cmd/api

test: ## Ejecuta los tests Go
	go test ./...

tidy: ## Sincroniza go.mod / go.sum
	go mod tidy

fmt: ## Formatea el código Go
	gofmt -w .

vet: ## Ejecuta go vet
	go vet ./...

lint: fmt vet ## Formatea y ejecuta vet

generate: ## Regenera DTOs e interfaz de servidor desde api/swagger.yaml
	go tool oapi-codegen -config api/oapi-codegen.yaml api/swagger.yaml
	go tool oapi-codegen -config api/oapi-codegen-server.yaml api/swagger.yaml

clean: ## Limpia artefactos de build
	@if exist bin rmdir /s /q bin

docker-up: ## Construye y levanta la BD Go y la API
	docker compose up -d --build

docker-down: ## Detiene el stack (mantiene volúmenes)
	docker compose down

docker-logs: ## Logs del stack en tiempo real
	docker compose logs -f

tag-check: ## Verifica que el tag baseline del API Java exista
	git -C ../deepdive-api show-ref --verify --quiet refs/tags/java-baseline-1.0.2

contract-sync: ## Copia el contrato y verifica que las 4 copias sean idénticas
	python parity/sync_contract.py

db-prepare: ## Genera las migraciones ordenadas para la BD de paridad
	python parity/prepare_schema.py

db-up: ## Levanta la BD de paridad
	docker compose up -d --wait parity-db

db-down: ## Baja la BD de paridad
	docker compose down

db-reset: ## Recrea la BD de paridad desde cero
	docker compose down -v
	$(MAKE) db-prepare db-up

parity-baseline: db-reset ## Captura el baseline Java en parity/expected/ (reinicia la BD antes)
	python parity/jwt_tokens.py capture

parity-check: db-reset ## Compara la captura actual con el baseline guardado (reinicia la BD antes)
	python parity/jwt_tokens.py check

parity-strict: db-reset ## Captura marcando los estados que difieren de expect_status
	python parity/jwt_tokens.py capture --strict

parity-selftest: ## Valida el arnes contra un servidor HTTP deterministico
	python parity/selftest.py
