package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	ebtypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/metamedica/metamedica-auth-typesense/internal/indexer"
	"github.com/metamedica/metamedica-auth-typesense/internal/indexer/handlers"
	"github.com/metamedica/metamedica-auth-typesense/internal/search"
	"github.com/typesense/typesense-go/typesense"
)

const (
	// Configuration - In a real app, these would be env vars or flags
	queueName       = "metamedica-auth-typesense-auth-events-queue"
	localStackURL   = "http://localhost:4566"
	typesenseURL    = "http://127.0.0.1:8108"
	typesenseAPIKey = "xyz"
	simulationPort  = ":8082"
	pollInterval    = 2 * time.Second
	region          = "us-east-1"
	eventBusName    = "metamedica-events"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("Starting Local Simulator (The Poller)...")

	// 1. Initialize Services
	// Shared Typesense Client
	tsClient := typesense.NewClient(
		typesense.WithServer(typesenseURL),
		typesense.WithAPIKey(typesenseAPIKey),
	)

	// Dispatcher & Handlers
	dispatcher := indexer.NewEventDispatcher()
	dispatcher.RegisterHandler(handlers.NewUserEventHandler(tsClient))
	dispatcher.RegisterHandler(handlers.NewTenantEventHandler(tsClient))
	dispatcher.RegisterHandler(handlers.NewRoleEventHandler(tsClient))
	dispatcher.RegisterHandler(handlers.NewGroupEventHandler(tsClient))
	dispatcher.RegisterHandler(handlers.NewClientEventHandler(tsClient))
	dispatcher.RegisterHandler(handlers.NewAuditLogEventHandler(tsClient))

	indexerSvc := indexer.NewService(typesenseURL, typesenseAPIKey, dispatcher)
	searchSvc := search.NewService(typesenseURL, typesenseAPIKey)

	// Ensure collection exists
	if err := indexerSvc.EnsureCollection(ctx); err != nil {
		log.Printf("Warning: Failed to ensure collection: %v", err)
	}

	// 2. Setup AWS Client (LocalStack)
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			PartitionID:   "aws",
			URL:           localStackURL,
			SigningRegion: region,
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithEndpointResolverWithOptions(customResolver),
		config.WithCredentialsProvider(aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
			return aws.Credentials{
				AccessKeyID:     "test",
				SecretAccessKey: "test",
				SessionToken:    "test",
				Source:          "HardcodedCredentials",
			}, nil
		})),
	)
	if err != nil {
		log.Fatalf("Unable to load SDK config, %v", err)
	}

	sqsClient := sqs.NewFromConfig(cfg)

	// Get Queue URL
	qParams := &sqs.GetQueueUrlInput{
		QueueName: aws.String(queueName),
	}
	qResult, err := sqsClient.GetQueueUrl(ctx, qParams)
	var queueURL *string
	if err != nil {
		log.Printf("Queue %s not found, attempting to create...", queueName)
		createResult, err := sqsClient.CreateQueue(ctx, &sqs.CreateQueueInput{
			QueueName: aws.String(queueName),
		})
		if err != nil {
			log.Printf("Failed to create queue: %v", err)
		} else {
			queueURL = createResult.QueueUrl
			log.Printf("Queue created successfully: %s", *queueURL)
		}
	} else {
		queueURL = qResult.QueueUrl
		log.Printf("Listening on Queue: %s", *queueURL)
	}

	// 3. Setup EventBridge (Bus -> Rule -> Target -> SQS)
	if queueURL != nil {
		setupEventBridge(ctx, cfg, *queueURL)
	}

	// 3. Start SQS Poller (Background Worker)
	go func() {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if queueURL == nil {
					// Try to resolve queue url again
					qResult, err := sqsClient.GetQueueUrl(ctx, qParams)
					if err == nil {
						queueURL = qResult.QueueUrl
						log.Printf("Queue found: %s", *queueURL)
					}
					continue
				}

				msgResult, err := sqsClient.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
					QueueUrl:            queueURL,
					MaxNumberOfMessages: 10,
					WaitTimeSeconds:     1, // Short polling for simulator
				})
				if err != nil {
					log.Printf("Error receiving messages: %v", err)
					continue
				}

				for _, msg := range msgResult.Messages {
					log.Printf("Processing Message: %s", *msg.MessageId)
					if err := indexerSvc.ProcessEvent(ctx, *msg.Body); err != nil {
						log.Printf("Failed to process event: %v", err)
						// In simulator, maybe we don't delete to retry? Or we just log.
					} else {
						// Delete message on success
						_, err := sqsClient.DeleteMessage(ctx, &sqs.DeleteMessageInput{
							QueueUrl:      queueURL,
							ReceiptHandle: msg.ReceiptHandle,
						})
						if err != nil {
							log.Printf("Failed to delete message: %v", err)
						}
					}
				}
			}
		}
	}()

	// Unified Search Endpoint (The ONLY endpoint)
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req search.UnifiedSearchRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
			return
		}

		results, err := searchSvc.UnifiedSearch(r.Context(), req)
		if err != nil {
			http.Error(w, fmt.Sprintf("Unified search error: %v", err), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	server := &http.Server{Addr: simulationPort, Handler: nil}

	go func() {
		log.Printf("Search API Simulator listening on %s", simulationPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// Wait for cleanup
	<-ctx.Done()
	log.Println("Shutting down simulator...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
}

func setupEventBridge(ctx context.Context, cfg aws.Config, queueURL string) {
	ebClient := eventbridge.NewFromConfig(cfg)
	sqsClient := sqs.NewFromConfig(cfg)

	// 1. Ensure Event Bus Exists
	_, err := ebClient.CreateEventBus(ctx, &eventbridge.CreateEventBusInput{
		Name: aws.String(eventBusName),
	})
	if err != nil {
		log.Printf("Note: EventBus creation might have failed or already exists: %v", err)
	} else {
		log.Printf("Ensured Event Bus '%s' exists.", eventBusName)
	}

	// 2. Create Rule
	ruleName := "LocalAuthEventsRule"
	log.Printf("Creating EventBridge Rule '%s'...", ruleName)
	ruleArn, err := ebClient.PutRule(ctx, &eventbridge.PutRuleInput{
		Name:         aws.String(ruleName),
		EventBusName: aws.String(eventBusName),
		EventPattern: aws.String(`{"source": ["com.metamedica.auth"]}`),
		State:        ebtypes.RuleStateEnabled, // Ensure RuleState is properly imported and used
	})
	if err != nil {
		log.Printf("Failed to create rule: %v", err)
		return
	}
	log.Printf("Rule created/updated. ARN: %s", *ruleArn.RuleArn)

	// 3. Get Queue ARN
	qAttr, err := sqsClient.GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{
		QueueUrl:       aws.String(queueURL),
		AttributeNames: []sqstypes.QueueAttributeName{sqstypes.QueueAttributeNameQueueArn},
	})
	if err != nil {
		log.Printf("Failed to get queue attributes: %v", err)
		return
	}
	queueArn := qAttr.Attributes[string(sqstypes.QueueAttributeNameQueueArn)]
	if queueArn == "" {
		log.Printf("Queue ARN not found")
		return
	}

	// 4. Create Target
	log.Printf("Putting Target for Queue %s...", queueArn)
	_, err = ebClient.PutTargets(ctx, &eventbridge.PutTargetsInput{
		Rule:         aws.String(ruleName),
		EventBusName: aws.String(eventBusName),
		Targets: []ebtypes.Target{
			{
				Id:  aws.String("SendToTypesenseQueue"),
				Arn: aws.String(queueArn),
			},
		},
	})
	if err != nil {
		log.Printf("Failed to put target: %v", err)
		return // Don't return, keep trying policy just in case
	}
	log.Println("Target created successfully.")
}
