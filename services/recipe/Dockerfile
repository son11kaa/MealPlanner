FROM golang:1.22-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /recipe-service ./services/recipe/cmd/app

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /recipe-service /app/recipe-service
COPY services/recipe/config.yaml /app/config.yaml
COPY services/recipe/internal/pb/swagger/recipe_api/recipe.swagger.json /app/swagger.json
ENV configPath=/app/config.yaml
ENV swaggerPath=/app/swagger.json
EXPOSE 50051 8080
ENTRYPOINT ["/app/recipe-service"]
