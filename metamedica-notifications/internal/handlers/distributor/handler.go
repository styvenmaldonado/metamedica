package distributor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"metamedica-notifications/domain"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/apigatewaymanagementapi"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-xray-sdk-go/xray"
)

type NotificationEvent struct {
	UserID         string                       `json:"user_id"`
	NotificationID string                       `json:"notification_id"`
	ResourceID     *string                      `json:"resource_id"`
	ResourceType   *string                      `json:"resource_type"`
	GroupID        *string                      `json:"group_id"`
	Type           string                       `json:"type"`
	Priority       int                          `json:"priority"`
	Channels       []domain.NotificationChannel `json:"channels"`
	Content        domain.Payload               `json:"content"`
}

func Handler(ctx context.Context, sqsEvent events.SQSEvent) error {
	sess := session.Must(session.NewSession())
	config := aws.NewConfig()
	if endpoint := os.Getenv("DYNAMODB_ENDPOINT"); endpoint != "" {
		config.WithEndpoint(endpoint)
	}
	dynamoClient := dynamodb.New(sess, config)
	xray.AWS(dynamoClient.Client)
	tableName := os.Getenv("TABLE_NAME")

	// We need the endpoint for APIGatewayManagementAPI.
	endpoint := os.Getenv("WEBSOCKET_API_ENDPOINT")

	// Create ApiGatewayManagementApi client
	apigw := apigatewaymanagementapi.New(sess, &aws.Config{
		Endpoint: aws.String(endpoint),
	})
	xray.AWS(apigw.Client)

	for _, record := range sqsEvent.Records {
		var event NotificationEvent
		if err := json.Unmarshal([]byte(record.Body), &event); err != nil {
			fmt.Printf("Failed to unmarshal SQS message: %v\n", err)
			continue
		}

		// Logic: Query Connections for UserID from DynamoDB
		// PK: USER#{UserID}, SK: CONN#{ConnectionID}
		// NOTE: WE need to assume a structure for connection storage.
		// In ws_connect handler we store them. Let's assume PK=USER#{userId} and SK starts with CONN#

		pk := fmt.Sprintf("USER#%s", event.UserID)
		fmt.Printf("Distributor: Querying connections for PK=%s\n", pk)

		input := &dynamodb.QueryInput{
			TableName:              aws.String(tableName),
			IndexName:              aws.String("GSI1"),
			KeyConditionExpression: aws.String("GSI1_PK = :pk AND begins_with(GSI1_SK, :sk)"),
			ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
				":pk": {S: aws.String(pk)},
				":sk": {S: aws.String("CONNECTION#")},
			},
		}

		result, err := dynamoClient.QueryWithContext(ctx, input)
		if err != nil {
			fmt.Printf("Failed to query connections for user %s: %v\n", event.UserID, err)
			continue
		}

		fmt.Printf("Distributor: Found %d connections\n", *result.Count)

		// Payload to send to client
		payloadBytes, _ := json.Marshal(event)

		for _, item := range result.Items {
			var connID string
			if item["ConnectionID"] != nil && item["ConnectionID"].S != nil {
				connID = *item["ConnectionID"].S
			} else if item["GSI1_SK"] != nil && item["GSI1_SK"].S != nil {
				// Fallback: Extract from GSI1_SK (CONNECTION#<ID>)
				// Length of "CONNECTION#" is 11
				val := *item["GSI1_SK"].S
				if len(val) > 11 {
					connID = val[11:]
				}
			}

			if connID == "" {
				fmt.Printf("Distributor: Skipping item with no ConnectionID: %v\n", item)
				continue
			}

			_, err := apigw.PostToConnectionWithContext(ctx, &apigatewaymanagementapi.PostToConnectionInput{
				ConnectionId: aws.String(connID),
				Data:         payloadBytes,
			})
			if err != nil {
				fmt.Printf("Failed to post to connection %s: %v\n", connID, err)
				// If 410 Gone, delete connection?
				// Simple implementation: just log.
			}
		}
	}

	return nil
}
