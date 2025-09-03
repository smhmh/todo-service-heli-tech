.PHONY: help run test cleanup

define check_exec
    @command -v $(1) >/dev/null 2>&1 || { echo "❌ ($1) is not installed!"; exit 1; }
endef

define check_docker
	$(call check_exec, docker)
	$(call check_exec, docker compose)
	@echo "✅ docker and docker compose are installed."
endef

help:
	@echo "Available targets:"
	@echo "  run			Build and run TODO service"
	@echo "  test			Run unit tests of TODO service"
	@echo "  cleanup		Remove running docker containers"

run:
	$(call check_docker)
	docker compose up -d --build postgres app

test:
	$(call check_docker)
	@echo "running postgres db"
	docker compose up -d postgres
	@echo "running tests"
	docker compose up --build app-test
	docker compose down

cleanup:
	$(call check_docker)
	docker compose down