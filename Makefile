.PHONY: help run

help:
	@echo "Available targets:"
	@echo "  run			Build and run TODO service"

run:
	@command -v docker >/dev/null 2>&1 || { echo "docker is not installed!"; exit 1; }
	@command -v docker compose >/dev/null 2>&1 || { echo "docker compose is not installed!"; exit 1; }
	@echo "docker and docker compose are installed."
	docker compose up -d --build