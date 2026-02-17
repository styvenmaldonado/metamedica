package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

const (
	docTypeOutbox          = "outbox"
	gsi2Unpublished        = "GSI2_Unpublished"
	gsi2PKUnpublishedValue = "OUTBOX#UNPUBLISHED"
)

// DynamoDBOutputboxRepository implements OutboxRepository for DynamoDB.
type DynamoDBOutputboxRepository struct {
	dbClient  *dynamodb.Client
	txManager *transactionManager
	tableName string
}

// NewDynamoDBOutputboxRepository creates a new DynamoDBOutputboxRepository.
func NewDynamoDBOutputboxRepository(dbClient *dynamodb.Client, txm *transactionManager, tableName string) *DynamoDBOutputboxRepository {
	return &DynamoDBOutputboxRepository{
		dbClient:  dbClient,
		txManager: txm,
		tableName: tableName,
	}
}

// Save persists an OutboxEntry to DynamoDB as part of a transaction.
func (r *DynamoDBOutputboxRepository) Save(ctx context.Context, entry *model.OutboxEntry) error {
	if r.txManager == nil {
		return errors.New("cannot save outside of a transaction")
	}
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}
	if entry.OccurredAt.IsZero() {
		entry.OccurredAt = time.Now().UTC()
	}

	// Set GSI keys for unpublished index
	gsi2pk := gsi2PKUnpublishedValue
	gsi2sk := entry.OccurredAt.Format(time.RFC3339Nano)
	entry.GSI2PK = &gsi2pk
	entry.GSI2SK = &gsi2sk

	pk := fmt.Sprintf("OUTBOX#%s", entry.ID.String())
	sk := fmt.Sprintf("EVENT#%s", entry.EventType)

	item, err := attributevalue.MarshalMap(entry)
	if err != nil {
		log.Printf("Error marshalling outbox entry: %v", err)
		return fmt.Errorf("failed to marshal outbox entry: %w", err)
	}
	item["PK"] = &types.AttributeValueMemberS{Value: pk}
	item["SK"] = &types.AttributeValueMemberS{Value: sk}
	item["DocType"] = &types.AttributeValueMemberS{Value: docTypeOutbox}
	// This is now handled by the GSI2PK, but we can keep it for simple boolean checks if needed
	item["Published"] = &types.AttributeValueMemberBOOL{Value: false}

	put := &types.Put{
		TableName: aws.String(r.tableName),
		Item:      item,
	}

	r.txManager.addTx(&types.TransactWriteItem{Put: put})

	return nil
}

// GetUnpublished retrieves a batch of unpublished OutboxEntry events using the GSI.
func (r *DynamoDBOutputboxRepository) GetUnpublished(ctx context.Context, limit int) ([]*model.OutboxEntry, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String(gsi2Unpublished),
		KeyConditionExpression: aws.String("GSI2_PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: gsi2PKUnpublishedValue},
		},
		Limit:            aws.Int32(int32(limit)),
		ScanIndexForward: aws.Bool(true), // Process oldest events first
	}

	result, err := r.dbClient.Query(ctx, input)
	if err != nil {
		log.Printf("Error getting unpublished outbox entries with GSI: %v", err)
		return nil, fmt.Errorf("failed to get unpublished outbox entries: %w", err)
	}

	var entries []*model.OutboxEntry
	for _, item := range result.Items {
		var entry model.OutboxEntry
		err = attributevalue.UnmarshalMap(item, &entry)
		if err != nil {
			log.Printf("Error unmarshalling outbox item: %v", err)
			continue
		}
		// Manually populate the SK for the MarkAsPublished optimization
		if sk, ok := item["SK"].(*types.AttributeValueMemberS); ok {
			entry.SK = sk.Value
		}
		entries = append(entries, &entry)
	}

	return entries, nil
}

// MarkAsPublished updates an OutboxEntry to mark it as published.
// It uses the full key (pk, sk) to perform an efficient update.
func (r *DynamoDBOutputboxRepository) MarkAsPublished(ctx context.Context, pk, sk string) error {
	now := time.Now().UTC()
	_, err := r.dbClient.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
		// Remove GSI keys to make it disappear from the sparse index
		UpdateExpression: aws.String("REMOVE GSI2_PK, GSI2_SK SET PublishedAt = :t, Published = :p"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":t": &types.AttributeValueMemberS{Value: now.Format(time.RFC3339)},
			":p": &types.AttributeValueMemberBOOL{Value: true},
		},
	})
	if err != nil {
		log.Printf("Error marking outbox entry %s as published: %v", pk, err)
		return fmt.Errorf("failed to mark outbox entry as published: %w", err)
	}
	return nil
}
