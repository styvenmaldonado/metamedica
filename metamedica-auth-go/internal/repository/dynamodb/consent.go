package dynamodb

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

const (
	docTypeConsent = "consent"
)

// DynamoDBConsentRepository implements ConsentRepository for DynamoDB.
type DynamoDBConsentRepository struct {
	dbClient  *dynamodb.Client
	txm       *transactionManager
	tableName string
}

// NewDynamoDBConsentRepository creates a new DynamoDBConsentRepository.
func NewDynamoDBConsentRepository(dbClient *dynamodb.Client, txm *transactionManager, tableName string) *DynamoDBConsentRepository {
	return &DynamoDBConsentRepository{
		dbClient:  dbClient,
		txm:       txm,
		tableName: tableName,
	}
}

// Save creates or updates a consent record in DynamoDB.
func (r *DynamoDBConsentRepository) Save(ctx context.Context, consent *model.Consent) error {
	consent.UpdatedAt = time.Now()
	if consent.CreatedAt.IsZero() {
		consent.CreatedAt = consent.UpdatedAt
	}

	item, err := attributevalue.MarshalMap(consent)
	if err != nil {
		return fmt.Errorf("failed to marshal consent: %w", err)
	}

	pk := fmt.Sprintf("USR#%s", consent.UserID.String())
	sk := fmt.Sprintf("CON#%s", consent.ClientID.String())

	item["PK"] = &types.AttributeValueMemberS{Value: pk}
	item["SK"] = &types.AttributeValueMemberS{Value: sk}
	item["DocType"] = &types.AttributeValueMemberS{Value: docTypeConsent}

	if r.txm != nil {
		txItem := &types.TransactWriteItem{
			Put: &types.Put{
				TableName: aws.String(r.tableName),
				Item:      item,
			},
		}
		r.txm.addTx(txItem)
		return nil
	}

	_, err = r.dbClient.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})

	if err != nil {
		log.Printf("Error saving consent for user %s and client %s: %v", consent.UserID, consent.ClientID, err)
		return fmt.Errorf("failed to save consent: %w", err)
	}

	return nil
}

// FindByUserAndClient retrieves a consent record for a given user and client.
func (r *DynamoDBConsentRepository) FindByUserAndClient(ctx context.Context, userID, clientID uuid.UUID) (*model.Consent, error) {
	pk := fmt.Sprintf("USR#%s", userID.String())
	sk := fmt.Sprintf("CON#%s", clientID.String())

	result, err := r.dbClient.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})

	if err != nil {
		log.Printf("Error getting consent for user %s and client %s: %v", userID, clientID, err)
		return nil, fmt.Errorf("failed to get consent: %w", err)
	}

	if result.Item == nil {
		return nil, repository.ErrConsentNotFound
	}

	var consent model.Consent
	err = attributevalue.UnmarshalMap(result.Item, &consent)
	if err != nil {
		log.Printf("Error unmarshalling consent item: %v", err)
		return nil, fmt.Errorf("failed to unmarshal consent: %w", err)
	}

	return &consent, nil
}
