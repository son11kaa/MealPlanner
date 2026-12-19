package recipe

import (
	"context"
	"fmt"

	pb "github.com/mealplanner/services/mealplan/internal/pb/recipe_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	client pb.RecipeServiceClient
}

func NewClient(addr string) (*Client, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial recipe service: %w", err)
	}
	return &Client{
		conn:   conn,
		client: pb.NewRecipeServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) GetRecipeByID(ctx context.Context, id string) (*pb.Recipe, error) {
	return c.client.GetRecipeByID(ctx, &pb.GetRecipeByIDRequest{Id: id})
}

func ScaleNutrition(r *pb.Recipe, servings int32) (protein, fat, carbs, calories float64) {
	totalWeightG := float64(r.WeightPerServingG * servings)
	factor := totalWeightG / 100.0
	protein = round2(r.ProteinPer_100G * factor)
	fat = round2(r.FatPer_100G * factor)
	carbs = round2(r.CarbsPer_100G * factor)
	calories = round2(r.CaloriesPer_100G * factor)
	return
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
