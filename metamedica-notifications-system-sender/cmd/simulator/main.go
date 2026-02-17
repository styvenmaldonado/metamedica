package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	ebtypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/metamedica/metamedica-notifications-system-sender/internal/handler"
	"github.com/metamedica/metamedica-notifications-system-sender/internal/ses"
)

const (
	queueName     = "metamedica-system-notifications-queue"
	eventBusName  = "metamedica-events"
	localStackURL = "http://localhost:4566"
	region        = "us-east-1"
	pollInterval  = 2 * time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("Starting Notifications System Sender Simulator...")

	// 1. Setup AWS Client (LocalStack)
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
				Source:          "SimulatorHardcodedCredentials",
			}, nil
		})),
	)
	if err != nil {
		log.Fatalf("Unable to load SDK config, %v", err)
	}

	// 2. Initialize Services & Dependencies
	sqsClient := sqs.NewFromConfig(cfg)
	ebClient := eventbridge.NewFromConfig(cfg)

	mailSender := ses.NewMockSender()
	notificationHandler := handler.NewNotificationHandler(mailSender)

	// 3. Infrastructure Setup (Seed)
	queueURL := setupInfrastructure(ctx, sqsClient, ebClient)

	// 4. Start SQS Poller
	log.Printf("Listening on Queue: %s", queueURL)
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutting down simulator...")
			return
		case <-ticker.C:
			msgResult, err := sqsClient.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
				QueueUrl:            aws.String(queueURL),
				MaxNumberOfMessages: 10,
				WaitTimeSeconds:     1,
			})
			if err != nil {
				log.Printf("Error receiving messages: %v", err)
				continue
			}

			if len(msgResult.Messages) > 0 {
				log.Printf("Received %d messages", len(msgResult.Messages))
				// Wrap in events.SQSEvent structure for the handler
				sqsEvent := translateToLambdaEvent(msgResult.Messages)

				if err := notificationHandler.ProcessSQSEvent(ctx, sqsEvent); err != nil {
					log.Printf("Handler error: %v", err)
				} else {
					// Delete messages from queue on success
					for _, msg := range msgResult.Messages {
						_, _ = sqsClient.DeleteMessage(ctx, &sqs.DeleteMessageInput{
							QueueUrl:      aws.String(queueURL),
							ReceiptHandle: msg.ReceiptHandle,
						})
					}
				}
			}
		}
	}
}

func setupInfrastructure(ctx context.Context, sqsClient *sqs.Client, ebClient *eventbridge.Client) string {
	// 1. Ensure Event Bus
	_, err := ebClient.CreateEventBus(ctx, &eventbridge.CreateEventBusInput{
		Name: aws.String(eventBusName),
	})
	if err != nil {
		log.Printf("Note: EventBus may already exist: %v", err)
	}

	// 2. Ensure SQS Queue
	createQResult, err := sqsClient.CreateQueue(ctx, &sqs.CreateQueueInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		log.Fatalf("Failed to ensure SQS queue: %v", err)
	}
	queueURL := *createQResult.QueueUrl

	// 3. Get Queue ARN for Target
	qAttr, _ := sqsClient.GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{
		QueueUrl:       aws.String(queueURL),
		AttributeNames: []sqstypes.QueueAttributeName{sqstypes.QueueAttributeNameQueueArn},
	})
	queueArn := qAttr.Attributes[string(sqstypes.QueueAttributeNameQueueArn)]

	// 4. Ensure Rule
	ruleName := "SimulatorNotificationsRule"
	_, err = ebClient.PutRule(ctx, &eventbridge.PutRuleInput{
		Name:         aws.String(ruleName),
		EventBusName: aws.String(eventBusName),
		EventPattern: aws.String(`{"source": ["com.metamedica.auth"], "detail-type": ["PasswordResetRequestedEvent", "UserPasswordChangedEvent", "UserRegisteredEvent"]}`),
		State:        ebtypes.RuleStateEnabled,
	})
	if err != nil {
		log.Printf("Error creating rule: %v", err)
	}

	// 5. Ensure Target
	_, err = ebClient.PutTargets(ctx, &eventbridge.PutTargetsInput{
		Rule:         aws.String(ruleName),
		EventBusName: aws.String(eventBusName),
		Targets: []ebtypes.Target{
			{
				Id:  aws.String("SimulatorSQSTarget"),
				Arn: aws.String(queueArn),
			},
		},
	})
	if err != nil {
		log.Printf("Error putting targets: %v", err)
	}

	log.Println("Infrastructure setup completed in LocalStack.")
	return queueURL
}

// translateToLambdaEvent converts SQS messages to events.SQSEvent
func translateToLambdaEvent(messages []sqstypes.Message) events.SQSEvent {
	var sqsRecords []events.SQSMessage
	for _, msg := range messages {
		sqsRecords = append(sqsRecords, events.SQSMessage{
			MessageId:     aws.ToString(msg.MessageId),
			ReceiptHandle: aws.ToString(msg.ReceiptHandle),
			Body:          aws.ToString(msg.Body),
			Attributes:    make(map[string]string),
		})
	}
	return events.SQSEvent{Records: sqsRecords}
}
