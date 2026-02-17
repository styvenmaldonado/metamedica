package list

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"

	"metamedica-notifications/domain"
	"metamedica-notifications/infrastructure/dynamodb"
	"metamedica-notifications/internal/application"
	"metamedica-notifications/internal/pkg/auth"
)

func Handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// 1. Extract params
	// 1. Extract params
	userID, err := auth.GetUserIDFromContext(request.RequestContext.Authorizer)
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusUnauthorized, Body: "Unauthorized"}, nil
	}

	limit := 10
	if l := request.QueryStringParameters["limit"]; l != "" {
		if val, err := strconv.Atoi(l); err == nil {
			limit = val
		}
	}

	nextToken := request.QueryStringParameters["nextToken"]

	// 2. Setup Dependency
	repo, err := dynamodb.NewDynamoRepository(os.Getenv("TABLE_NAME"))
	if err != nil {
		println("DynamoRepository Init Error:", err.Error())
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: "Internal Error"}, nil
	}
	service := application.NewNotificationService(repo)

	var status *domain.DeliveryStatus
	if s := request.QueryStringParameters["status"]; s != "" {
		st := domain.DeliveryStatus(s)
		status = &st
	}

	// 3. Execute
	items, next, err := service.ListNotifications(ctx, userID, status, limit, nextToken)
	if err != nil {
		// Log the error for debugging
		println("ListNotifications Error:", err.Error())
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: err.Error()}, nil
	}

	// 4. Response
	resp := map[string]interface{}{
		"items":     items,
		"nextToken": next,
	}
	body, _ := json.Marshal(resp)

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}
