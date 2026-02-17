package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"metamedica-notifications/internal/handlers/ws_connect"
)

func handler(ctx context.Context, request events.APIGatewayWebsocketProxyRequest) (events.APIGatewayProxyResponse, error) {
	return ws_connect.Handler(ctx, request)
}

func main() {
	lambda.Start(handler)
}
