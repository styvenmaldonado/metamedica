package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/metamedica/metamedica-auth-typesense/internal/indexer"
	"github.com/metamedica/metamedica-auth-typesense/internal/indexer/handlers"
	"github.com/typesense/typesense-go/typesense"
)

var svc *indexer.Service

func init() {
	host := os.Getenv("TYPESENSE_HOST")
	apiKey := os.Getenv("TYPESENSE_API_KEY")
	if host == "" || apiKey == "" {
		log.Fatal("TYPESENSE_HOST and TYPESENSE_API_KEY must be set")
	}

	// Initialize Typesense Client explicitly to share with handlers
	client := typesense.NewClient(
		typesense.WithServer(host),
		typesense.WithAPIKey(apiKey),
	)

	// Initialize Dispatcher
	dispatcher := indexer.NewEventDispatcher()

	// Register Handlers
	dispatcher.RegisterHandler(handlers.NewUserEventHandler(client))
	dispatcher.RegisterHandler(handlers.NewTenantEventHandler(client))
	dispatcher.RegisterHandler(handlers.NewRoleEventHandler(client))
	dispatcher.RegisterHandler(handlers.NewGroupEventHandler(client))
	dispatcher.RegisterHandler(handlers.NewClientEventHandler(client))
	dispatcher.RegisterHandler(handlers.NewAuditLogEventHandler(client))

	// Initialize Service with Dispatcher
	// We pass the URL/Key again because NewService creates its own client currently,
	// but we refactored NewService to take URL/Key and Dispatcher.
	// Ideally we should refactor NewService to take the client or create it once, but sticking to signature:
	// NewService(url, apiKey, dispatcher)
	svc = indexer.NewService(host, apiKey, dispatcher)
}

func handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	// Ensure collection exists (idempotent-ish check)
	// In prod, this might be done separately or cached, but for now it's fine.
	if err := svc.EnsureCollection(ctx); err != nil {
		log.Printf("Error ensuring collection: %v", err)
		// Don't fail the batch for this, but could be critical.
	}

	for _, message := range sqsEvent.Records {
		// SQS messages from EventBridge via Rule might be wrapped or raw.
		// Usually, the body of the SQS message IS the EventBridge event JSON.
		if err := svc.ProcessEvent(ctx, message.Body); err != nil {
			log.Printf("Error processing message %s: %v", message.MessageId, err)
			return err // Returning error triggers SQS retry/DLQ logic for the batch (or individual if configured)
		}
	}
	return nil
}

func main() {
	lambda.Start(handler)
}
