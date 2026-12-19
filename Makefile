.PHONY: proto-gen up down test logs

proto-gen:
	@export PATH=$$PATH:$$(go env GOPATH)/bin; \
	protoc -I api \
	  --go_out=services/recipe/internal/pb --go_opt=paths=source_relative \
	  --go-grpc_out=services/recipe/internal/pb --go-grpc_opt=paths=source_relative \
	  --grpc-gateway_out=services/recipe/internal/pb --grpc-gateway_opt=paths=source_relative \
	  --openapiv2_out=services/recipe/internal/pb/swagger --openapiv2_opt=logtostderr=true \
	  api/recipe_api/recipe.proto; \
	protoc -I api \
	  --go_out=services/mealplan/internal/pb --go_opt=paths=source_relative \
	  --go-grpc_out=services/mealplan/internal/pb --go-grpc_opt=paths=source_relative \
	  --grpc-gateway_out=services/mealplan/internal/pb --grpc-gateway_opt=paths=source_relative \
	  --openapiv2_out=services/mealplan/internal/pb/swagger --openapiv2_opt=logtostderr=true \
	  api/mealplan_api/mealplan.proto; \
	protoc -I api \
	  --go_out=services/mealplan/internal/pb --go_opt=paths=source_relative \
	  --go-grpc_out=services/mealplan/internal/pb --go-grpc_opt=paths=source_relative \
	  api/recipe_api/recipe.proto; \
	echo "proto generation done"

up:
	docker compose up --build -d

down:
	docker compose down -v

test:
	go test ./services/recipe/internal/services/recipeService/ -v -cover
	go test ./services/mealplan/internal/services/mealplanService/ -v -cover

logs:
	docker compose logs -f
