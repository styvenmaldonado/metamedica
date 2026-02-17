package archive

import (
	"context"
	"encoding/json"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"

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

	notificationID := request.PathParameters["id"]
	if notificationID == "" {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusBadRequest, Body: "Missing notification id"}, nil
	}

	// 2. Setup Dependency
	repo, err := dynamodb.NewDynamoRepository(os.Getenv("TABLE_NAME"))
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: "Internal Error"}, nil
	}
	service := application.NewNotificationService(repo)

	// 3. Execute
	if err := service.ArchiveNotification(ctx, userID, notificationID); err != nil {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: err.Error()}, nil
	}

	// 4. Response
	resp := map[string]string{
		"message": "Notification archived",
		"id":      notificationID,
	}
	body, _ := json.Marshal(resp)

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}
