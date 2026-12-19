# MealPlanner — микросервисная система рецептов и планов питания

## Архитектура

Два микросервиса на **Go** с **единой структурой**, как в эталонном проекте:

| Сервис | gRPC | HTTP (Gateway) | Swagger UI |
|--------|------|----------------|------------|
| **recipe-service** | `:50051` | `:8080` | http://localhost:8080/docs/ |
| **mealplan-service** | `:50052` | `:8081` | http://localhost:8081/docs/ |

### Принципы

- **Вся бизнес-логика** — только через gRPC (protobuf, HTTP/2)
- **HTTP-слой** — исключительно grpc-gateway + раздача Swagger
- **Нет ручных REST-контроллеров**
- **Межсервисное общение** — только сгенерированный gRPC-клиент (mealplan → recipe)
- **Async** — Apache Kafka, топик `meal.cooked`
- **PostgreSQL** — отдельная БД на сервис
- **Redis** — кэширование (готово к подключению)
- **Swagger** генерируется из `.proto` через `protoc-gen-openapiv2`

### main.go (как в эталоне)

```go
func main() {
    cfg, err := config.LoadConfig(os.Getenv("configPath"))
    // ...
    storage := bootstrap.InitPGStorage(cfg)
    recipeService := bootstrap.InitRecipeService(storage)
    mealCookedConsumer := bootstrap.InitMealCookedConsumer(cfg, recipeService)
    recipeApi := bootstrap.InitRecipeServiceAPI(recipeService)
    bootstrap.AppRun(*recipeApi, mealCookedConsumer, cfg.Server.GRPCPort, cfg.Server.HTTPPort)
}
```

### Структура каждого сервиса

```
services/<service>/
├── cmd/app/main.go
├── config/config.go + config.yaml
├── internal/
│   ├── api/<service>_api/     # реализация pb.Unimplemented*Server
│   ├── bootstrap/             # Init* + AppRun (gRPC + Gateway)
│   ├── models/                # доменные модели
│   ├── pb/<service>_api/      # сгенерированный код
│   ├── pb/swagger/            # swagger.json
│   ├── services/              # бизнес-логика
│   ├── storage/pgstorage/     # Postgres
│   └── consumer/              # Kafka (recipe)
└── Dockerfile
```

## Запуск

```bash
docker compose up --build -d
# подождать ~40 сек
curl http://localhost:8080/health
curl http://localhost:8081/health
```

Swagger UI:
- Recipe: http://localhost:8080/docs/
- MealPlan: http://localhost:8081/docs/

## Примеры (через Gateway = «Try it out» в Swagger)

```bash
# Создать рецепт
curl -X POST http://localhost:8080/recipes \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Творожная запеканка",
    "description": "Запеканка из творога",
    "cookingTime": 40,
    "servings": 4,
    "weightPerServingG": 180,
    "proteinPer100g": 12,
    "fatPer100g": 6,
    "carbsPer100g": 15,
    "ingredients": [
      {"name": "Творог", "quantity": 500, "unit": "g"},
      {"name": "Яйцо", "quantity": 2, "unit": "pieces"}
    ]
  }'

# Список
curl http://localhost:8080/recipes

# Пересчёт на 2 порции
curl "http://localhost:8080/recipes/<id>/for-plan?servings=2"

# План
curl -X POST http://localhost:8081/meal-plans \
  -H "Content-Type: application/json" \
  -d '{"name":"Week 1","startDate":"01.01.2026","endDate":"07.01.2026"}'

# Слот
curl -X POST http://localhost:8081/meal-plans/<planId>/slots \
  -H "Content-Type: application/json" \
  -d '{"recipeId":"<id>","mealDate":"02.01.2026","mealType":"breakfast","servings":2}'

# КБЖУ за день
curl "http://localhost:8081/nutrition/day?date=02.01.2026"

# Приготовлено → Kafka → cookedCount++
curl -X POST http://localhost:8081/meal-plans/slots/<slotId>/cooked
```

## Генерация proto

```bash
make proto-gen
```

## Тесты

```bash
make test
```

## Остановка

```bash
docker compose down -v
```
