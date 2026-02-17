package dynamodb

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// DynamoDBClientRepository implements the repository for Clients using DynamoDB.
type DynamoDBClientRepository struct {
	dbClient  *dynamodb.Client
	txm       *transactionManager
	tableName string
}

func NewDynamoDBClientRepository(dbClient *dynamodb.Client, txm *transactionManager, tableName string) *DynamoDBClientRepository {
	return &DynamoDBClientRepository{
		dbClient:  dbClient,
		txm:       txm,
		tableName: tableName,
	}
}

const (
	docTypeClient = "client"
)

func (r *DynamoDBClientRepository) Save(ctx context.Context, client *model.Client) error {
	item, err := attributevalue.MarshalMap(client)
	if err != nil {
		return fmt.Errorf("failed to marshal client: %w", err)
	}

	pk := fmt.Sprintf("CLIENT#%s", client.ID.String())
	sk := fmt.Sprintf("CLIENT#%s", client.ID.String())
	gsi1Pk := fmt.Sprintf("CLIENTID#%s", client.ClientID)
	gsi1Sk := fmt.Sprintf("CLIENTID#%s", client.ClientID)
	gsi2Pk := fmt.Sprintf("TENANT#%s", client.TenantID.String())
	gsi2Sk := fmt.Sprintf("CLIENT#%s", client.ID.String())

	item["PK"] = &types.AttributeValueMemberS{Value: pk}
	item["SK"] = &types.AttributeValueMemberS{Value: sk}
	item["DocType"] = &types.AttributeValueMemberS{Value: docTypeClient}
	item["GSI1_PK"] = &types.AttributeValueMemberS{Value: gsi1Pk}
	item["GSI1_SK"] = &types.AttributeValueMemberS{Value: gsi1Sk}
	item["GSI3_PK"] = &types.AttributeValueMemberS{Value: gsi2Pk}
	item["GSI3_SK"] = &types.AttributeValueMemberS{Value: gsi2Sk}

	put := &types.Put{
		TableName: &r.tableName,
		Item:      item,
	}

	r.txm.addTx(&types.TransactWriteItem{Put: put})
	return nil
}

func (r *DynamoDBClientRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Client, error) {
	pk := fmt.Sprintf("CLIENT#%s", id.String())
	sk := fmt.Sprintf("CLIENT#%s", id.String())

	result, err := r.dbClient.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get client by ID: %w", err)
	}

	if result.Item == nil {
		return nil, nil // Client not found
	}

	var client model.Client
	err = attributevalue.UnmarshalMap(result.Item, &client)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal client: %w", err)
	}

	return &client, nil
}

func (r *DynamoDBClientRepository) FindByClientID(ctx context.Context, clientID string) (*model.Client, error) {
	gsi1Pk := fmt.Sprintf("CLIENTID#%s", clientID)

	queryInput := &dynamodb.QueryInput{
		TableName:              &r.tableName,
		IndexName:              &[]string{"GSI1"}[0],
		KeyConditionExpression: &[]string{"GSI1_PK = :gsi1pk"}[0],
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":gsi1pk": &types.AttributeValueMemberS{Value: gsi1Pk},
		},
	}

	result, err := r.dbClient.Query(ctx, queryInput)
	if err != nil {
		return nil, fmt.Errorf("failed to query client by client id: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, nil // Client not found
	}

	if len(result.Items) > 1 {
		return nil, fmt.Errorf("data inconsistency: multiple clients found for client id %s", clientID)
	}

	var client model.Client
	if err := attributevalue.UnmarshalMap(result.Items[0], &client); err != nil {
		return nil, fmt.Errorf("failed to unmarshal client from query: %w", err)
	}

	return &client, nil
}

func (r *DynamoDBClientRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.Client, error) {
	gsi3Pk := fmt.Sprintf("TENANT#%s", tenantID.String())

	queryInput := &dynamodb.QueryInput{
		TableName:              &r.tableName,
		IndexName:              &[]string{"GSI3"}[0],
		KeyConditionExpression: &[]string{"GSI3_PK = :gsi3pk"}[0],
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":gsi3pk": &types.AttributeValueMemberS{Value: gsi3Pk},
		},
	}

	result, err := r.dbClient.Query(ctx, queryInput)
	if err != nil {
		return nil, fmt.Errorf("failed to query clients by tenant id: %w", err)
	}

	var clients []*model.Client
	for _, item := range result.Items {
		var client model.Client
		if err := attributevalue.UnmarshalMap(item, &client); err != nil {
			return nil, fmt.Errorf("failed to unmarshal client from query: %w", err)
		}
		clients = append(clients, &client)
	}

	return clients, nil
}

func (r *DynamoDBClientRepository) Update(ctx context.Context, client *model.Client) error {
	// For DynamoDB, a save is an upsert, so we can just use the save method.
	return r.Save(ctx, client)
}

func (r *DynamoDBClientRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pk := fmt.Sprintf("CLIENT#%s", id.String())
	sk := fmt.Sprintf("CLIENT#%s", id.String())

	deleteItem := &types.Delete{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	}
	r.txm.addTx(&types.TransactWriteItem{Delete: deleteItem})
	return nil
}
