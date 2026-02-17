package config

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/google/uuid"
)

type Repository interface {
	SaveLog(ctx context.Context, entry LogEntry) error
}

type DynamoRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewDynamoRepository(client *dynamodb.Client, tableName string) *DynamoRepository {
	return &DynamoRepository{
		client:    client,
		tableName: tableName,
	}
}

type auditItem struct {
	PK      string `dynamodbav:"PK"`
	SK      string `dynamodbav:"SK"`
	GSI1_PK string `dynamodbav:"GSI1_PK"`
	GSI1_SK string `dynamodbav:"GSI1_SK"`
	LogEntry
}

func (r *DynamoRepository) SaveLog(ctx context.Context, entry LogEntry) error {
	id := uuid.New().String()
	ts := entry.Timestamp.Format(time.RFC3339Nano)

	// PK: TENANT#<tenant_id>
	// SK: AUDIT#<timestamp>#<uuid>
	// GSI1: Permite buscar logs por usuario
	item := auditItem{
		PK:       fmt.Sprintf("TENANT#%s", entry.TenantID),
		SK:       fmt.Sprintf("AUDIT#%s#%s", ts, id),
		GSI1_PK:  fmt.Sprintf("USER#%s", entry.UserID),
		GSI1_SK:  fmt.Sprintf("AUDIT#%s", ts),
		LogEntry: entry,
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("failed to marshal audit log: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to put item to dynamodb: %w", err)
	}

	return nil
}
