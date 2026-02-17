package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"

	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

const (
	RolePKPrefix = "ROLE#"
)

type DynamoDBRoleRepository struct {
	dbClient  *dynamodb.Client
	txm       *transactionManager
	userRepo  repository.UserRepository
	tableName string
}

func NewDynamoDBRoleRepository(dbClient *dynamodb.Client, txm *transactionManager, userRepo repository.UserRepository, tableName string) *DynamoDBRoleRepository {
	return &DynamoDBRoleRepository{
		dbClient:  dbClient,
		txm:       txm,
		userRepo:  userRepo,
		tableName: tableName,
	}
}

func (r *DynamoDBRoleRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Role, error) {
	pk := fmt.Sprintf("%s%s", RolePKPrefix, id.String())
	sk := "METADATA"

	out, err := r.dbClient.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get role: %w", err)
	}

	if out.Item == nil {
		return nil, nil
	}

	var item model.Role
	if err := attributevalue.UnmarshalMap(out.Item, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal role item: %w", err)
	}
	return &item, nil
}

func (r *DynamoDBRoleRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*model.Role, error) {
	if len(ids) == 0 {
		return []*model.Role{}, nil
	}

	// Deduplicate IDs to avoid processing the same ID multiple times
	uniqueIDs := make(map[uuid.UUID]struct{})
	for _, id := range ids {
		uniqueIDs[id] = struct{}{}
	}

	var keys []map[string]types.AttributeValue
	for id := range uniqueIDs {
		pk := fmt.Sprintf("%s%s", RolePKPrefix, id.String())
		sk := "METADATA"
		keys = append(keys, map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		})
	}

	// BatchGetItem has a limit of 100 items (or 16MB)
	// For simplicity, we assume we won't hit this limit with roles per user (usually < 10)
	// If needed, we should implement chunking.
	input := &dynamodb.BatchGetItemInput{
		RequestItems: map[string]types.KeysAndAttributes{
			r.tableName: {
				Keys: keys,
			},
		},
	}

	out, err := r.dbClient.BatchGetItem(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to batch get roles: %w", err)
	}

	var roles []*model.Role
	roleItems := out.Responses[r.tableName]
	if err := attributevalue.UnmarshalListOfMaps(roleItems, &roles); err != nil {
		return nil, fmt.Errorf("failed to unmarshal roles: %w", err)
	}

	return roles, nil
}

func (r *DynamoDBRoleRepository) Save(ctx context.Context, role *model.Role) error {
	item, err := attributevalue.MarshalMap(role)
	if err != nil {
		return fmt.Errorf("failed to marshal role: %w", err)
	}

	// Add single-table design keys
	pk := fmt.Sprintf("%s%s", RolePKPrefix, role.ID.String())
	sk := "METADATA"

	item["PK"] = &types.AttributeValueMemberS{Value: pk}
	item["SK"] = &types.AttributeValueMemberS{Value: sk}
	item["type"] = &types.AttributeValueMemberS{Value: "Role"}

	transactItem := &types.TransactWriteItem{
		Put: &types.Put{
			TableName: aws.String(r.tableName),
			Item:      item,
		},
	}
	r.txm.addTx(transactItem)
	return nil
}

func (r *DynamoDBRoleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	pk := fmt.Sprintf("%s%s", RolePKPrefix, id.String())
	sk := "METADATA"

	key, err := attributevalue.MarshalMap(map[string]string{
		"PK": pk,
		"SK": sk,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal key: %w", err)
	}

	transactItem := &types.TransactWriteItem{
		Delete: &types.Delete{
			TableName: aws.String(r.tableName),
			Key:       key,
		},
	}
	r.txm.addTx(transactItem)
	return nil
}

func (r *DynamoDBRoleRepository) GetByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.Role, error) {
	// Since we don't have a dedicated index for TenantID on Roles yet (GSI usage TBD),
	// and the number of roles is expected to be small, we use a Scan with Filter.
	// In production with high volume, this should use a GSI.
	out, err := r.dbClient.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("begins_with(PK, :pkPrefix) AND tenant_id = :tid"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkPrefix": &types.AttributeValueMemberS{Value: RolePKPrefix},
			":tid":      &types.AttributeValueMemberS{Value: tenantID.String()},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan roles by tenant: %w", err)
	}

	var roles []*model.Role
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &roles); err != nil {
		return nil, fmt.Errorf("failed to unmarshal roles: %w", err)
	}

	return roles, nil
}

func (r *DynamoDBRoleRepository) CountUsersByRoleID(ctx context.Context, roleID uuid.UUID) (int, error) {
	return r.userRepo.CountByRoleID(ctx, roleID)
}
