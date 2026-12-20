default: setup

.PHONY: docs

help:  	## Show this help.
	@fgrep -h "##" $(MAKEFILE_LIST) | fgrep -v fgrep | sed -e 's/\\$$//' | sed -e 's/##//'

setup: 	## Setup command
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3
	go install github.com/swaggo/swag/cmd/swag@v1.16.6

grpc: ## Generate gRPC files
	for file in api/*.proto; do \
		name=$$(basename "$$file" .proto); \
		name=$${name//_/-}; \
		mkdir -p "./pkg/proto-gen/$$name"; \
		protoc -I./api \
			--go_out=./pkg/proto-gen/$$name --go_opt=paths=source_relative \
			--go-grpc_out=./pkg/proto-gen/$$name --go-grpc_opt=paths=source_relative \
			"$$file"; \
	done

docs: ## Generate Swagger/OpenAPI docs for the calidum rotae service
	cd cmd/calidum-rotae-service && \
		go run github.com/swaggo/swag/cmd/swag@v1.16.6 init \
			-g main.go -o docs --parseDependency --parseInternal

##########################################
####### Docker related commands ##########
##########################################
docker-compose:
	@docker-compose build --no-cache && docker-compose up

docker-compose-dev:
	@docker-compose -f docker-compose.dev.yml up --build

tilde-dev: ## Run only calidum-rotae, cluster and github services locally
	@bash -c ' \
	set -euo pipefail; \
	pids=""; \
	cleanup() { if [ -n "$$pids" ]; then kill $$pids 2>/dev/null || true; fi; }; \
	trap cleanup EXIT INT TERM; \
	set -a; if [ -f .env ]; then . ./.env; fi; set +a; \
	go run ./cmd/cluster-provider --port 7000 --dev & pids="$$! $$pids"; \
	go run ./cmd/github-provider --port 8000 & pids="$$! $$pids"; \
	go run ./cmd/calidum-rotae-service \
		--port 3005 \
		--cluster_provider_hostname localhost \
		--cluster_provider_port 7000 \
		--github_provider_hostname localhost \
		--github_provider_port 8000 \
		--allowed_domains "http://localhost*" & pids="$$! $$pids"; \
	wait -n; \
	'
