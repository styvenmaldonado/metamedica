package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/metamedica/metamedica-lambda-authorizer/internal/handler"
)

func main() {
	lambda.Start(handler.Handler)
}
