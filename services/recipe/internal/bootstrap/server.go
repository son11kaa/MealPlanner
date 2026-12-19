package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	recipeapi "github.com/mealplanner/services/recipe/internal/api/recipe_api"
	mealcookedconsumer "github.com/mealplanner/services/recipe/internal/consumer/meal_cooked_consumer"
	pb "github.com/mealplanner/services/recipe/internal/pb/recipe_api"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(api recipeapi.RecipeServiceAPI, consumer *mealcookedconsumer.MealCookedConsumer, grpcPort, httpPort int) {
	go consumer.Consume(context.Background())
	go func() {
		if err := runGRPCServer(api, grpcPort); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()

	if err := runGatewayServer(grpcPort, httpPort); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCServer(api recipeapi.RecipeServiceAPI, port int) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	s := grpc.NewServer()
	pb.RegisterRecipeServiceServer(s, &api)
	slog.Info("gRPC-server listening", "port", port)
	return s.Serve(lis)
}

func runGatewayServer(grpcPort, httpPort int) error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if swaggerPath == "" {
		swaggerPath = "internal/pb/swagger/recipe_api/recipe.swagger.json"
	}
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})
	r.Get("/docs", serveSwaggerUI)
	r.Get("/docs/*", serveSwaggerUI)

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	endpoint := fmt.Sprintf("localhost:%d", grpcPort)
	if err := pb.RegisterRecipeServiceHandlerFromEndpoint(ctx, mux, endpoint, opts); err != nil {
		panic(err)
	}
	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening", "port", httpPort)
	return http.ListenAndServe(fmt.Sprintf(":%d", httpPort), r)
}

func serveSwaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!DOCTYPE html>
<html>
<head>
  <title>Recipe Service API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>
  SwaggerUIBundle({ url: '/swagger.json', dom_id: '#swagger-ui' });
</script>
</body>
</html>`)
}
