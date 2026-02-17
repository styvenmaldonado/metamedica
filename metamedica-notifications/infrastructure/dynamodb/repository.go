package dynamodb

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/aws/aws-xray-sdk-go/xray"

	"metamedica-notifications/domain"
)

type DynamoRepository struct {
	client    *dynamodb.DynamoDB
	tableName string
}

func NewDynamoRepository(tableName string) (*DynamoRepository, error) {
	sess, err := session.NewSession()
	if err != nil {
		return nil, err
	}
	config := aws.NewConfig()
	if endpoint := os.Getenv("DYNAMODB_ENDPOINT"); endpoint != "" {
		config.WithEndpoint(endpoint)
	}
	client := dynamodb.New(sess, config)
	xray.AWS(client.Client)
	return &DynamoRepository{
		client:    client,
		tableName: tableName,
	}, nil
}

// Internal struct for DynamoDB mapping
type notificationItem struct {
	PK           string                       `json:"PK"`
	SK           string                       `json:"SK"`
	GSI1_PK      string                       `json:"GSI1_PK,omitempty"`
	GSI1_SK      string                       `json:"GSI1_SK,omitempty"`
	Type         string                       `json:"Type"`
	ResourceID   string                       `json:"ResourceID"`
	ResourceType string                       `json:"ResourceType"`
	Channels     []domain.NotificationChannel `json:"Channels"`
	GroupID      string                       `json:"GroupID"`
	Priority     int                          `json:"Priority"`
	Content      domain.Payload               `json:"Content"`
	Metadata     map[string]string            `json:"Metadata"`
	Status       domain.DeliveryStatus        `json:"Status"`
	CreatedAt    time.Time                    `json:"CreatedAt"`
	ReadAt       *time.Time                   `json:"ReadAt,omitempty"`
}

func (r *DynamoRepository) Save(ctx context.Context, n *domain.Notification) error {
	pk := fmt.Sprintf("USER#%s", n.UserID)
	sk := fmt.Sprintf("NOTIF#%s", n.ID)

	item := notificationItem{
		PK:           pk,
		SK:           sk,
		Type:         n.Type,
		ResourceID:   n.ResourceID,
		ResourceType: n.ResourceType,
		Channels:     n.Channels,
		GroupID:      n.GroupID,
		Priority:     n.Priority,
		Content:      n.Content,
		Metadata:     n.Metadata,
		Status:       n.Status,
		CreatedAt:    n.CreatedAt,
		ReadAt:       n.ReadAt,
	}

	// GSI for Unread count
	if n.Status == domain.StatusUnread {
		item.GSI1_PK = pk
		item.GSI1_SK = fmt.Sprintf("STATUS#%s", domain.StatusUnread)
	}

	av, err := dynamodbattribute.MarshalMap(item)
	if err != nil {
		return err
	}

	input := &dynamodb.PutItemInput{
		Item:      av,
		TableName: aws.String(r.tableName),
	}

	_, err = r.client.PutItemWithContext(ctx, input)
	return err
}

func (r *DynamoRepository) UpdateStatus(ctx context.Context, userID string, id domain.NotificationID, status domain.DeliveryStatus) error {
	pk := fmt.Sprintf("USER#%s", userID)
	sk := fmt.Sprintf("NOTIF#%s", id)

	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]*dynamodb.AttributeValue{
			"PK": {S: aws.String(pk)},
			"SK": {S: aws.String(sk)},
		},
		UpdateExpression: aws.String("SET #s = :status, ReadAt = :readAt"),
		ExpressionAttributeNames: map[string]*string{
			"#s": aws.String("Status"),
		},
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":status": {S: aws.String(string(status))},
			":readAt": {S: aws.String(time.Now().UTC().Format(time.RFC3339))},
		},
	}

	// Update GSI1 if status changed (e.g. to maintain Unread count)
	// Complication: The GSI1 "STATUS#UNREAD" logic in Save() puts item in GSI.
	// We might need to DELETE the GSI keys if status becomes READ.
	// Single table design nuance:
	// In Save(): If UNREAD -> GSI1_PK=PK, GSI1_SK=STATUS#UNREAD
	// If we change to READ, we should remove GSI1_PK/SK from the item to remove it from the index.
	if status == domain.StatusRead || status == domain.StatusArchived {
		input.UpdateExpression = aws.String("SET #s = :status, ReadAt = :readAt REMOVE GSI1_PK, GSI1_SK")
	}

	_, err := r.client.UpdateItemWithContext(ctx, input)
	return err
}

// Fixing the interface implementation to match what is needed.
// Actually I will implement UpdateStatus assuming I have userID.
// I will change the interface in the repository struct if needed, but the domain interface is fixed.
// Let's add a todo or implement GetUnreadCount for now which is critical.

func (r *DynamoRepository) GetUnreadCount(ctx context.Context, userID string) (int, error) {
	pk := fmt.Sprintf("USER#%s", userID)
	gsiSkPrefix := fmt.Sprintf("STATUS#%s", domain.StatusUnread)

	// Using Query on GSI1
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("GSI1"),
		KeyConditionExpression: aws.String("GSI1_PK = :pk AND begins_with(GSI1_SK, :sk)"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk": {S: aws.String(pk)},
			":sk": {S: aws.String(gsiSkPrefix)},
		},
		Select: aws.String(dynamodb.SelectCount), // Efficient count
	}

	result, err := r.client.QueryWithContext(ctx, input)
	if err != nil {
		return 0, err
	}

	return int(*result.Count), nil
}

func (r *DynamoRepository) MarkAllAsRead(ctx context.Context, userID string) error {
	// Query all UNREAD notifications from GSI1
	pk := fmt.Sprintf("USER#%s", userID)
	gsiSkPrefix := fmt.Sprintf("STATUS#%s", domain.StatusUnread)

	// We need to fetch ID to update the main table
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("GSI1"),
		KeyConditionExpression: aws.String("GSI1_PK = :pk AND begins_with(GSI1_SK, :sk)"),
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":pk": {S: aws.String(pk)},
			":sk": {S: aws.String(gsiSkPrefix)},
		},
	}

	// Iterate and update. NOTE: In a high volume scenario, this should be done with BatchWrite or asynchronously.
	// For this implementation, we will iterate and UpdateItem one by one for simplicity and strict consistency.
	err := r.client.QueryPagesWithContext(ctx, input, func(page *dynamodb.QueryOutput, lastPage bool) bool {
		for _, item := range page.Items {
			// Extract Notification ID from GSI or PK/SK
			// The Item in GSI contains the projected attributes. GSI1_SK is "STATUS#UNREAD".
			// But wait, the GSI Keys are GSI1_PK and GSI1_SK. But we also projected all attributes?
			// In template, ProjectionType: ALL. So we have PK and SK.

			if item["SK"] == nil || item["PK"] == nil {
				continue
			}

			// Update Status to READ
			// This mimics UpdateStatus logic
			updateInput := &dynamodb.UpdateItemInput{
				TableName: aws.String(r.tableName),
				Key: map[string]*dynamodb.AttributeValue{
					"PK": item["PK"],
					"SK": item["SK"],
				},
				UpdateExpression: aws.String("SET #s = :status, ReadAt = :readAt REMOVE GSI1_PK, GSI1_SK"),
				ExpressionAttributeNames: map[string]*string{
					"#s": aws.String("Status"),
				},
				ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
					":status": {S: aws.String(string(domain.StatusRead))},
					":readAt": {S: aws.String(time.Now().UTC().Format(time.RFC3339))},
				},
			}

			// Ignorar errores individuales para intentar completar todos
			r.client.UpdateItemWithContext(ctx, updateInput)
		}
		return true // continue iteration
	})

	return err
}

func (r *DynamoRepository) FetchByUser(ctx context.Context, userID string, status *domain.DeliveryStatus, limit int, nextToken string) ([]domain.Notification, string, error) {
	pk := fmt.Sprintf("USER#%s", userID)

	input := &dynamodb.QueryInput{
		TableName:        aws.String(r.tableName),
		Limit:            aws.Int64(int64(limit)),
		ScanIndexForward: aws.Bool(false), // Newest first
	}

	if status != nil {
		// Use GSI1 for filtering by status
		input.IndexName = aws.String("GSI1")
		input.KeyConditionExpression = aws.String("GSI1_PK = :pk AND GSI1_SK = :sk")
		input.ExpressionAttributeValues = map[string]*dynamodb.AttributeValue{
			":pk": {S: aws.String(pk)},
			":sk": {S: aws.String(fmt.Sprintf("STATUS#%s", *status))},
		}
	} else {
		// Use Main Table PK for all
		input.KeyConditionExpression = aws.String("PK = :pk")
		input.ExpressionAttributeValues = map[string]*dynamodb.AttributeValue{
			":pk": {S: aws.String(pk)},
		}
	}

	if nextToken != "" {
		decodedBytes, err := base64.StdEncoding.DecodeString(nextToken)
		if err == nil {
			var startKey map[string]*dynamodb.AttributeValue
			if jsonErr := json.Unmarshal(decodedBytes, &startKey); jsonErr == nil {
				input.ExclusiveStartKey = startKey
			}
		}
	}

	result, err := r.client.QueryWithContext(ctx, input)
	if err != nil {
		return nil, "", err
	}

	var items []notificationItem
	if err := dynamodbattribute.UnmarshalListOfMaps(result.Items, &items); err != nil {
		return nil, "", err
	}

	notifications := make([]domain.Notification, len(items))
	for i, item := range items {
		notifications[i] = domain.Notification{
			ID:        domain.NotificationID(item.SK[6:]), // Remove NOTIF#
			UserID:    userID,
			Type:      item.Type,
			Priority:  item.Priority,
			Content:   item.Content,
			Metadata:  item.Metadata,
			Status:    item.Status,
			CreatedAt: item.CreatedAt,
			ReadAt:    item.ReadAt,
		}
	}

	var newNextToken string
	if len(result.LastEvaluatedKey) > 0 {
		keyBytes, err := json.Marshal(result.LastEvaluatedKey)
		if err == nil {
			newNextToken = base64.StdEncoding.EncodeToString(keyBytes)
		}
	}

	return notifications, newNextToken, nil
}
