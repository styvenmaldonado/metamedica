package create

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"math/rand"

	"github.com/aws/aws-lambda-go/events"
	"github.com/oklog/ulid/v2"

	"metamedica-notifications/domain"
	"metamedica-notifications/infrastructure/dynamodb"
)

type CreateNotificationRequest struct {
	UserID       string                       `json:"user_id"`
	ResourceID   string                       `json:"resource_id"`
	ResourceType string                       `json:"resource_type"`
	Type         string                       `json:"type"`
	Channels     []domain.NotificationChannel `json:"channels"`
	GroupID      string                       `json:"group_id"`
	Priority     int                          `json:"priority"`
	Content      domain.Payload               `json:"content"`
	Metadata     map[string]string            `json:"metadata"`
}

func Handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var req CreateNotificationRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusBadRequest, Body: "Invalid request body"}, nil
	}

	// Basic Validation (Improve with a validator library in production)
	if req.UserID == "" || req.Type == "" || req.Content.Title == "" {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusBadRequest, Body: "Missing required fields"}, nil
	}

	// Default to WEBSOCKET if no channels specified
	if len(req.Channels) == 0 {
		req.Channels = []domain.NotificationChannel{domain.ChannelWebSocket}
	}

	repo, err := dynamodb.NewDynamoRepository(os.Getenv("TABLE_NAME"))
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: "Database connection error"}, nil
	}

	// Generate ULID
	entropy := ulid.Monotonic(rand.New(rand.NewSource(time.Now().UnixNano())), 0)
	id := ulid.MustNew(ulid.Now(), entropy).String()

	notif := &domain.Notification{
		ID:           domain.NotificationID(id),
		UserID:       req.UserID,
		ResourceID:   req.ResourceID,
		ResourceType: req.ResourceType,
		Type:         req.Type,
		Channels:     req.Channels,
		GroupID:      req.GroupID,
		Priority:     req.Priority,
		Content:      req.Content,
		Metadata:     req.Metadata,
		Status:       domain.StatusUnread,
		CreatedAt:    time.Now().UTC(),
	}

	if err := repo.Save(ctx, notif); err != nil {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusInternalServerError, Body: "Failed to save notification"}, nil
	}

	respBody, _ := json.Marshal(map[string]interface{}{
		"id":      notif.ID,
		"message": "Notification created successfully",
	})

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusCreated,
		Body:       string(respBody),
	}, nil
}
