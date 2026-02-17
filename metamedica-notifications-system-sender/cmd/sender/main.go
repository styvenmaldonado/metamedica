package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/metamedica/metamedica-notifications-system-sender/internal/handler"
	"github.com/metamedica/metamedica-notifications-system-sender/internal/ses"
)

func main() {
	ctx := context.Background()

	// Load AWS configuration
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	// Initialize SES sender
	sesClient := sesv2.NewFromConfig(cfg)
	senderEmail := os.Getenv("SES_SENDER_EMAIL")
	if senderEmail == "" {
		senderEmail = "no-reply@metamedica.io"
	}

	mailSender := ses.NewSESSender(sesClient, ses.SESConfig{
		SenderEmail: senderEmail,
	})

	// Initialize handler
	notificationHandler := handler.NewNotificationHandler(mailSender)

	// Start Lambda handler
	lambda.Start(notificationHandler.ProcessSQSEvent)
}
