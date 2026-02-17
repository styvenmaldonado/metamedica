package ws_connect

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-xray-sdk-go/xray"
)

func Handler(ctx context.Context, request events.APIGatewayWebsocketProxyRequest) (events.APIGatewayProxyResponse, error) {
	connectionID := request.RequestContext.ConnectionID
	routeKey := request.RequestContext.RouteKey

	// Extract UserID from Authorizer
	// In WebSocket context, Authorizer is interface{}, need to cast to map
	authContext, ok := request.RequestContext.Authorizer.(map[string]interface{})
	if !ok {
		fmt.Printf("Error: Authorizer context is not a map: %v\n", request.RequestContext.Authorizer)
		return events.APIGatewayProxyResponse{StatusCode: 401, Body: "Unauthorized"}, nil
	}

	val, ok := authContext["principalId"]
	if !ok {
		return events.APIGatewayProxyResponse{StatusCode: 401, Body: "No principalId"}, nil
	}
	userID, ok := val.(string)
	if !ok {
		return events.APIGatewayProxyResponse{StatusCode: 401, Body: "Invalid principalId"}, nil
	}

	sess := session.Must(session.NewSession())
	config := aws.NewConfig()
	if endpoint := os.Getenv("DYNAMODB_ENDPOINT"); endpoint != "" {
		config.WithEndpoint(endpoint)
	}
	svc := dynamodb.New(sess, config)
	xray.AWS(svc.Client)
	tableName := os.Getenv("TABLE_NAME")

	if routeKey == "$connect" {
		if userID == "" {
			return events.APIGatewayProxyResponse{StatusCode: 400, Body: "Missing userId"}, nil
		}

		// Store connection
		// PK: CONNECTION#<ConnID>
		// GSI1_PK: USER#<UserID>, GSI1_SK: CONNECTION#<ConnID>

		input := &dynamodb.PutItemInput{
			TableName: aws.String(tableName),
			Item: map[string]*dynamodb.AttributeValue{
				"PK":           {S: aws.String(fmt.Sprintf("CONNECTION#%s", connectionID))},
				"SK":           {S: aws.String("CONNECTION")}, // Static SK for simple access
				"GSI1_PK":      {S: aws.String(fmt.Sprintf("USER#%s", userID))},
				"GSI1_SK":      {S: aws.String(fmt.Sprintf("CONNECTION#%s", connectionID))},
				"ConnectionID": {S: aws.String(connectionID)},
				"UserID":       {S: aws.String(userID)},
				"TTL":          {N: aws.String(fmt.Sprintf("%d", time.Now().Add(2*time.Hour).Unix()))},
			},
		}

		_, err := svc.PutItem(input)
		if err != nil {
			fmt.Printf("Error PutItem: %v\n", err)
			return events.APIGatewayProxyResponse{StatusCode: 500}, nil
		}

		return events.APIGatewayProxyResponse{StatusCode: 200}, nil

	} else if routeKey == "$disconnect" {
		// We should delete the connection.
		// Since we use connectionID as PK, we can delete directly.
		input := &dynamodb.DeleteItemInput{
			TableName: aws.String(tableName),
			Key: map[string]*dynamodb.AttributeValue{
				"PK": {S: aws.String(fmt.Sprintf("CONNECTION#%s", connectionID))},
				"SK": {S: aws.String("CONNECTION")},
			},
		}

		_, err := svc.DeleteItem(input)
		if err != nil {
			fmt.Printf("Error DeleteItem: %v\n", err)
			return events.APIGatewayProxyResponse{StatusCode: 500}, nil
		}
		return events.APIGatewayProxyResponse{StatusCode: 200}, nil
	}

	return events.APIGatewayProxyResponse{StatusCode: 200}, nil
}
