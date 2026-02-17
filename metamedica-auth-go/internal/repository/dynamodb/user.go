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
	docTypeUser = "user"
)

// DynamoDBUserRepository implements UserRepository for DynamoDB.
type DynamoDBUserRepository struct {
	dbClient  *dynamodb.Client
	txManager *transactionManager
	tableName string
}

// NewDynamoDBUserRepository creates a new DynamoDBUserRepository.
func NewDynamoDBUserRepository(dbClient *dynamodb.Client, txm *transactionManager, tableName string) *DynamoDBUserRepository {
	return &DynamoDBUserRepository{
		dbClient:  dbClient,
		txManager: txm,
		tableName: tableName,
	}
}

// GetByID retrieves a User by its ID from DynamoDB.
func (r *DynamoDBUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	pk := fmt.Sprintf("USR#%s", id.String())
	sk := fmt.Sprintf("USR#%s", id.String())

	result, err := r.dbClient.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil {
		log.Printf("Error getting user by ID %s: %v", id, err)
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	if result.Item == nil {
		return nil, nil // User not found
	}

	var user model.User
	//log.Printf("Attempting to unmarshal item from GetByID: %+v", result.Item)
	err = attributevalue.UnmarshalMap(result.Item, &user)
	if err != nil {
		log.Printf("Error unmarshalling user item: %v", err)
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

// GetByEmail retrieves a User by email from DynamoDB using the GSI1 index.
// If tenantID is uuid.Nil, it performs a global search by email, which is used for login.
// If tenantID is provided, it finds the user with that email within the specific tenant.
func (r *DynamoDBUserRepository) GetByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*model.User, error) {
	gsi1Pk := fmt.Sprintf("EMAIL#%s", email)
	//log.Printf("Querying GSI1 with GSI1_PK: %s", gsi1Pk)

	var queryInput *dynamodb.QueryInput
	var err error

	if tenantID == uuid.Nil {
		// Initial authentication scenario: search by email across all tenants.
		// Using ExpressionAttributeNames is a good practice to avoid issues with reserved words.
		queryInput = &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			IndexName:              aws.String("GSI1"),
			KeyConditionExpression: aws.String("#gsi1pk = :gsi1pk"),
			ExpressionAttributeNames: map[string]string{
				"#gsi1pk": "GSI1_PK",
			},
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":gsi1pk": &types.AttributeValueMemberS{Value: gsi1Pk},
			},
		}
	} else {
		// Normal scenario: search by email within a specific tenant.
		gsi1Sk := fmt.Sprintf("TENANT#%s", tenantID.String())
		queryInput = &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			IndexName:              aws.String("GSI1"),
			KeyConditionExpression: aws.String("#gsi1pk = :gsi1pk AND #gsi1sk = :gsi1sk"),
			ExpressionAttributeNames: map[string]string{
				"#gsi1pk": "GSI1_PK",
				"#gsi1sk": "GSI1_SK",
			},
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":gsi1pk": &types.AttributeValueMemberS{Value: gsi1Pk},
				":gsi1sk": &types.AttributeValueMemberS{Value: gsi1Sk},
			},
		}
	}

	result, err := r.dbClient.Query(ctx, queryInput)
	if err != nil {
		log.Printf("Error querying user by email %s and tenant %s: %v", email, tenantID, err)
		return nil, fmt.Errorf("failed to query user by email: %w", err)
	}

	//log.Printf("Query by email %s returned %d items.", email, len(result.Items))

	if len(result.Items) == 0 {
		return nil, nil // User not found
	}

	// With unique emails, we expect only one result when searching globally.
	// If more are found, it's a data integrity issue.
	if len(result.Items) > 1 && tenantID == uuid.Nil {
		log.Printf("CRITICAL: Data inconsistency. Found %d users for globally unique email %s.", len(result.Items), email)
		return nil, fmt.Errorf("data inconsistency: multiple users found for email %s", email)
	}

	var user model.User
	if err := attributevalue.UnmarshalMap(result.Items[0], &user); err != nil {
		log.Printf("Error unmarshalling user item from query: %v. Item: %v", err, result.Items[0])
		return nil, fmt.Errorf("failed to unmarshal user from query: %w", err)
	}

	return &user, nil
}

// Save persists a User aggregate to DynamoDB as part of a transaction.
func (r *DynamoDBUserRepository) Save(ctx context.Context, user *model.User) error {
	if r.txManager == nil {
		return errors.New("cannot save outside of a transaction")
	}

	item, err := attributevalue.MarshalMap(user)
	if err != nil {
		log.Printf("Error marshalling user to map: %v", err)
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	// Add keys for DynamoDB single-table design
	pk := fmt.Sprintf("USR#%s", user.ID.String())
	sk := fmt.Sprintf("USR#%s", user.ID.String())
	gsi1Pk := fmt.Sprintf("EMAIL#%s", user.Email)
	gsi1Sk := fmt.Sprintf("TENANT#%s", user.TenantID.String())

	item["PK"] = &types.AttributeValueMemberS{Value: pk}
	item["SK"] = &types.AttributeValueMemberS{Value: sk}
	item["DocType"] = &types.AttributeValueMemberS{Value: docTypeUser}
	item["GSI1_PK"] = &types.AttributeValueMemberS{Value: gsi1Pk}
	item["GSI1_SK"] = &types.AttributeValueMemberS{Value: gsi1Sk}

	// Note: The GSI4 for roles needs to be handled carefully.
	// This simple loop adds the last role's GSI key, overwriting previous ones.
	// If a user can have multiple roles, a different strategy is needed to query this.
	// For now, replicating the original logic.
	for _, roleID := range user.RoleIDs {
		gsi4Pk := fmt.Sprintf("ROLE#%s", roleID.String())
		gsi4Sk := fmt.Sprintf("USER#%s", user.ID.String())
		item["GSI4_PK"] = &types.AttributeValueMemberS{Value: gsi4Pk}
		item["GSI4_SK"] = &types.AttributeValueMemberS{Value: gsi4Sk}
	}

	put := &types.Put{
		TableName: aws.String(r.tableName),
		Item:      item,
	}
	r.txManager.addTx(&types.TransactWriteItem{Put: put})

	return nil
}

// UpdateLastLogin updates the LastLoginAt timestamp for a user as part of a transaction.
func (r *DynamoDBUserRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	if r.txManager == nil {
		return errors.New("cannot update outside of a transaction")
	}
	pk := fmt.Sprintf("USR#%s", userID.String())
	sk := fmt.Sprintf("USR#%s", userID.String())

	update := &types.Update{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
		UpdateExpression: aws.String("SET LastLoginAt = :t"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":t": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", time.Now().Unix())},
		},
	}
	r.txManager.addTx(&types.TransactWriteItem{Update: update})
	return nil
}

// Delete removes a user from DynamoDB as part of a transaction.
func (r *DynamoDBUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if r.txManager == nil {
		return errors.New("cannot delete outside of a transaction")
	}
	pk := fmt.Sprintf("USR#%s", id.String())
	sk := fmt.Sprintf("USR#%s", id.String())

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

func (r *DynamoDBUserRepository) CountByRoleID(ctx context.Context, roleID uuid.UUID) (int, error) {
	gsi4Pk := fmt.Sprintf("ROLE#%s", roleID.String())

	result, err := r.dbClient.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("GSI4_UsersByRole"),
		KeyConditionExpression: aws.String("GSI4_PK = :gsi4pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":gsi4pk": &types.AttributeValueMemberS{Value: gsi4Pk},
		},
		Select: types.SelectCount,
	})
	if err != nil {
		log.Printf("Error querying user by role id %s: %v", roleID, err)
		return 0, fmt.Errorf("failed to query user by role id: %w", err)
	}

	return int(result.Count), nil
}

// AddUserToGroup adds a user to a specific group within a transaction.
func (r *DynamoDBUserRepository) AddUserToGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	if r.txManager == nil {
		return errors.New("cannot update outside of a transaction")
	}

	// Fetch the user to get current group IDs
	user, err := r.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user %s: %w", userID, err)
	}
	if user == nil {
		return fmt.Errorf("user %s not found", userID)
	}

	// Check if user is already in the group
	for _, id := range user.GroupIDs {
		if id == groupID {
			return fmt.Errorf("user %s is already in group %s", userID, groupID)
		}
	}

	user.GroupIDs = append(user.GroupIDs, groupID)
	user.UpdatedAt = time.Now()

	// Use the existing Save method to put the updated user in the transaction
	return r.Save(ctx, user)
}

// RemoveUserFromGroup removes a user from a specific group within a transaction.
func (r *DynamoDBUserRepository) RemoveUserFromGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	if r.txManager == nil {
		return errors.New("cannot update outside of a transaction")
	}

	// Fetch the user to get current group IDs
	user, err := r.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user %s: %w", userID, err)
	}
	if user == nil {
		return fmt.Errorf("user %s not found", userID)
	}

	// Find and remove the groupID
	found := false
	for i, id := range user.GroupIDs {
		if id == groupID {
			user.GroupIDs = append(user.GroupIDs[:i], user.GroupIDs[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("user %s is not in group %s", userID, groupID)
	}

	user.UpdatedAt = time.Now()

	// Use the existing Save method to put the updated user in the transaction
	return r.Save(ctx, user)
}
