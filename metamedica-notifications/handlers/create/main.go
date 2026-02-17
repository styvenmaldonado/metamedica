package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"metamedica-notifications/internal/handlers/create"
)

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return create.Handler(ctx, request)
}

func main() {
	lambda.Start(handler)
}
