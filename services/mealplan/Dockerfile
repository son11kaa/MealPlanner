FROM golang:1.22-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /mealplan-service ./services/mealplan/cmd/app

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /mealplan-service /app/mealplan-service
COPY services/mealplan/config.yaml /app/config.yaml
COPY services/mealplan/internal/pb/swagger/mealplan_api/mealplan.swagger.json /app/swagger.json
ENV configPath=/app/config.yaml
ENV swaggerPath=/app/swagger.json
EXPOSE 50052 8081
ENTRYPOINT ["/app/mealplan-service"]
