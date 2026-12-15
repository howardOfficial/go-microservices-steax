.PHONY: proto tidy up down logs smoke

# Генерация gRPC-стабов.
# Требуются: protoc, protoc-gen-go, protoc-gen-go-grpc
#   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
proto:
	mkdir -p proto/gen
	protoc --proto_path=proto \
		--go_out=proto/gen --go_opt=paths=source_relative \
		--go-grpc_out=proto/gen --go-grpc_opt=paths=source_relative \
		proto/catalog/v1/catalog.proto proto/wallet/v1/wallet.proto

tidy:
	@for m in proto services/*; do (cd $$m && go mod tidy); done

up:
	docker compose up --build

down:
	docker compose down -v

logs:
	docker compose logs -f

smoke:
	@echo "== register =="
	@curl -s -X POST http://localhost:8080/register -H "Content-Type: application/json" \
		-d '{"username":"alice","email":"alice@example.com","password":"secret123"}'
	@echo ""
	@echo "== login =="
	@curl -s -X POST http://localhost:8080/login -H "Content-Type: application/json" \
		-d '{"username":"alice","password":"secret123"}'
	@echo ""
