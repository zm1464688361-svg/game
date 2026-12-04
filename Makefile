.PHONY: run build test tidy api-gen docker-up docker-down lint

# 本地启动（依赖 docker-compose 里的 MySQL/Redis/Kafka）
run:
	go run gateway.go -f etc/gateway-api.yaml

build:
	go build -o bin/gateway-api.exe gateway.go

test:
	go test ./... -v -count=1

tidy:
	go mod tidy && go vet ./...

# API 定义变更后重新生成 handler/logic/types（.api 是唯一事实来源）
api-gen:
	goctl api go -api api/gateway.api -dir .

docker-up:
	docker compose -f deploy/docker-compose.yml up -d

docker-down:
	docker compose -f deploy/docker-compose.yml down

lint:
	go vet ./... && gofmt -l .
