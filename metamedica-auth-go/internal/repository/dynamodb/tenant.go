package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

const (
	docTypeTenant = "tenant"
)

// DynamoDBTenantRepository implements TenantRepository for DynamoDB.
type DynamoDBTenantRepository struct {
	dbClient  *dynamodb.Client
	txManager *transactionManager
	tableName string
}

// NewDynamoDBTenantRepository creates a new DynamoDBTenantRepository.
func NewDynamoDBTenantRepository(dbClient *dynamodb.Client, txm *transactionManager, tableName string) *DynamoDBTenantRepository {
	return &DynamoDBTenantRepository{
		dbClient:  dbClient,
		txManager: txm,
		tableName: tableName,
	}
}

// GetByID retrieves a Tenant by its ID from DynamoDB.
func (r *DynamoDBTenantRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	pk := fmt.Sprintf("TNT#%s", id.String())
	sk := fmt.Sprintf("TNT#%s", id.String())

	result, err := r.dbClient.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil {
		log.Printf("Error getting tenant by ID %s: %v", id, err)
		return nil, fmt.Errorf("failed to get tenant by ID: %w", err)
	}

	if result.Item == nil {
		return nil, nil // Tenant not found
	}

	var tenant model.Tenant
	err = attributevalue.UnmarshalMap(result.Item, &tenant)
	if err != nil {
		log.Printf("Error unmarshalling tenant item: %v", err)
		return nil, fmt.Errorf("failed to unmarshal tenant: %w", err)
	}

	return &tenant, nil
}

// GetByName retrieves a Tenant by name from DynamoDB using GSI1.
func (r *DynamoDBTenantRepository) GetByName(ctx context.Context, name string) (*model.Tenant, error) {
	gsi1Pk := fmt.Sprintf("TENANT_NAME#%s", name)
	// We're assuming the GSI1_SK will also contain a unique identifier for tenant name lookups if needed.
	// For now, just searching by GSI1_PK is sufficient if name is unique.
	// A common pattern is GSI1_SK = "DOC#TENANT" to limit results to tenant documents.
	gsi1Sk := "DOC#TENANT"

	result, err := r.dbClient.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("GSI1"), // Assuming GSI1 is indexed on GSI1_PK and GSI1_SK
		KeyConditionExpression: aws.String("GSI1_PK = :gsi1pk AND GSI1_SK = :gsi1sk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":gsi1pk": &types.AttributeValueMemberS{Value: gsi1Pk},
			":gsi1sk": &types.AttributeValueMemberS{Value: gsi1Sk},
		},
	})
	if err != nil {
		log.Printf("Error querying tenant by name %s: %v", name, err)
		return nil, fmt.Errorf("failed to query tenant by name: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, nil // Tenant not found
	}
	if len(result.Items) > 1 {
		return nil, fmt.Errorf("multiple tenants found for name %s", name)
	}

	var tenant model.Tenant
	err = attributevalue.UnmarshalMap(result.Items[0], &tenant)
	if err != nil {
		log.Printf("Error unmarshalling tenant item from query: %v", err)
		return nil, fmt.Errorf("failed to unmarshal tenant from query: %w", err)
	}

	return &tenant, nil
}

// Save persists a Tenant aggregate to DynamoDB as part of a transaction.
func (r *DynamoDBTenantRepository) Save(ctx context.Context, tenant *model.Tenant) error {
	if r.txManager == nil {
		return errors.New("cannot save outside of a transaction")
	}

	pk := fmt.Sprintf("TNT#%s", tenant.ID.String())
	sk := fmt.Sprintf("TNT#%s", tenant.ID.String())
	gsi1Pk := fmt.Sprintf("TENANT_NAME#%s", tenant.Name)
	gsi1Sk := "DOC#TENANT" // To identify tenant documents in GSI1

	// Marcar DocType para identificar el tipo de entidad en un diseño de tabla única
	tenant.DocType = docTypeTenant

	item, err := attributevalue.MarshalMap(tenant)
	if err != nil {
		log.Printf("Error marshalling tenant to map: %v", err)
		return fmt.Errorf("failed to marshal tenant: %w", err)
	}
	item["PK"] = &types.AttributeValueMemberS{Value: pk}
	item["SK"] = &types.AttributeValueMemberS{Value: sk}
	item["GSI1_PK"] = &types.AttributeValueMemberS{Value: gsi1Pk}
	item["GSI1_SK"] = &types.AttributeValueMemberS{Value: gsi1Sk}

	put := &types.Put{
		TableName: aws.String(r.tableName),
		Item:      item,
	}
	r.txManager.addTx(&types.TransactWriteItem{Put: put})

	return nil
}

// Delete removes a tenant from DynamoDB as part of a transaction. (Optional, depending on business rules)
// Delete removes a tenant from DynamoDB as part of a transaction.
func (r *DynamoDBTenantRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if r.txManager == nil {
		return errors.New("cannot delete outside of a transaction")
	}
	pk := fmt.Sprintf("TNT#%s", id.String())
	sk := fmt.Sprintf("TNT#%s", id.String())

	deleteItem := &types.Delete{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	}
	r.txManager.addTx(&types.TransactWriteItem{Delete: deleteItem})
	return nil
}
