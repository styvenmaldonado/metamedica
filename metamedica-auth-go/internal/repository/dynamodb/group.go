package dynamodb

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"

	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	repo "github.com/metamedica/metamedica-auth-go/internal/repository"
)

type groupRepository struct {
	db        *dynamodb.Client
	tableName string
}

func NewGroupRepository(db *dynamodb.Client, tableName string) repo.GroupRepository {
	return &groupRepository{
		db:        db,
		tableName: tableName,
	}
}

type groupDb struct {
	PK          string    `dynamodbav:"PK"`
	SK          string    `dynamodbav:"SK"`
	ID          uuid.UUID `dynamodbav:"ID"`
	TenantID    uuid.UUID `dynamodbav:"TenantID"`
	Name        string    `dynamodbav:"Name"`
	Description string    `dynamodbav:"Description"`
	CreatedAt   time.Time `dynamodbav:"CreatedAt"`
	UpdatedAt   time.Time `dynamodbav:"UpdatedAt"`
}

func (r *groupRepository) Create(ctx context.Context, group *model.Group) error {
	group.CreatedAt = time.Now()
	group.UpdatedAt = time.Now()

	dbGroup := groupDb{
		PK:          fmt.Sprintf("TENANT#%s", group.TenantID.String()),
		SK:          fmt.Sprintf("GROUP#%s", group.ID.String()),
		ID:          group.ID,
		TenantID:    group.TenantID,
		Name:        group.Name,
		Description: group.Description,
		CreatedAt:   group.CreatedAt,
		UpdatedAt:   group.UpdatedAt,
	}

	av, err := attributevalue.MarshalMap(dbGroup)
	if err != nil {
		return fmt.Errorf("failed to marshal group: %w", err)
	}

	_, err = r.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                av,
		ConditionExpression: aws.String("attribute_not_exists(PK) AND attribute_not_exists(SK)"),
	})

	if err != nil {
		if _, ok := err.(*types.ConditionalCheckFailedException); ok {
			return fmt.Errorf("group with ID %s already exists for tenant %s: %w", group.ID, group.TenantID, err)
		}
		return fmt.Errorf("failed to create group: %w", err)
	}

	return nil
}

func (r *groupRepository) FindByID(ctx context.Context, tenantID, groupID uuid.UUID) (*model.Group, error) {
	pk := fmt.Sprintf("TENANT#%s", tenantID.String())
	sk := fmt.Sprintf("GROUP#%s", groupID.String())

	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get group by ID: %w", err)
	}

	if out.Item == nil {
		return nil, nil // Group not found, return nil error
	}

	var dbGroup groupDb
	if err := attributevalue.UnmarshalMap(out.Item, &dbGroup); err != nil {
		return nil, fmt.Errorf("failed to unmarshal group: %w", err)
	}

	return &model.Group{
		ID:          dbGroup.ID,
		TenantID:    dbGroup.TenantID,
		Name:        dbGroup.Name,
		Description: dbGroup.Description,
		CreatedAt:   dbGroup.CreatedAt,
		UpdatedAt:   dbGroup.UpdatedAt,
	}, nil
}

func (r *groupRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.Group, error) {
	pk := fmt.Sprintf("TENANT#%s", tenantID.String())

	out, err := r.db.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pk},
			":sk": &types.AttributeValueMemberS{Value: "GROUP#"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query groups by tenant ID: %w", err)
	}

	var groups []*model.Group
	for _, item := range out.Items {
		var dbGroup groupDb
		if err := attributevalue.UnmarshalMap(item, &dbGroup); err != nil {
			return nil, fmt.Errorf("failed to unmarshal group from query results: %w", err)
		}
		groups = append(groups, &model.Group{
			ID:          dbGroup.ID,
			TenantID:    dbGroup.TenantID,
			Name:        dbGroup.Name,
			Description: dbGroup.Description,
			CreatedAt:   dbGroup.CreatedAt,
			UpdatedAt:   dbGroup.UpdatedAt,
		})
	}

	return groups, nil
}

func (r *groupRepository) Update(ctx context.Context, group *model.Group) error {
	group.UpdatedAt = time.Now()
	pk := fmt.Sprintf("TENANT#%s", group.TenantID.String())
	sk := fmt.Sprintf("GROUP#%s", group.ID.String())

	// Using UpdateExpression for more robust updates
	updateExpression := "SET #name = :name, #description = :description, #updatedAt = :updatedAt"
	expressionAttributeNames := map[string]string{
		"#name":        "Name",
		"#description": "Description",
		"#updatedAt":   "UpdatedAt",
	}
	expressionAttributeValues, err := attributevalue.MarshalMap(map[string]interface{}{
		":name":        group.Name,
		":description": group.Description,
		":updatedAt":   group.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal update values: %w", err)
	}

	_, err = r.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(r.tableName),
		Key:                       map[string]types.AttributeValue{"PK": &types.AttributeValueMemberS{Value: pk}, "SK": &types.AttributeValueMemberS{Value: sk}},
		UpdateExpression:          aws.String(updateExpression),
		ExpressionAttributeNames:  expressionAttributeNames,
		ExpressionAttributeValues: expressionAttributeValues,
		ConditionExpression:       aws.String("attribute_exists(PK) AND attribute_exists(SK)"), // Ensure item exists
	})
	if err != nil {
		if _, ok := err.(*types.ConditionalCheckFailedException); ok {
			return fmt.Errorf("group not found to update for tenant %s, group %s: %w", group.TenantID, group.ID, err)
		}
		return fmt.Errorf("failed to update group: %w", err)
	}
	return nil
}

func (r *groupRepository) Delete(ctx context.Context, tenantID, groupID uuid.UUID) error {
	pk := fmt.Sprintf("TENANT#%s", tenantID.String())
	sk := fmt.Sprintf("GROUP#%s", groupID.String())

	_, err := r.db.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}
	return nil
}
