package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"metamedica-notifications/internal/handlers/distributor"
)

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	return distributor.Handler(ctx, sqsEvent)
}

func main() {
	lambda.Start(handler)
}
