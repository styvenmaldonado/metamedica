//go:build integration

package dynamodb

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
	dynamodbclient "github.com/metamedica/metamedica-auth-go/internal/client/dynamodb"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	dbClient  *dynamodbclient.Client
	tableName = "metamedica-auth-integration-test"
)

// TestMain sets up the DynamoDB table for integration tests
func TestMain(m *testing.M) {
	ctx := context.Background()

	// Localstack endpoint
	endpoint := "http://localhost:4566"

	awsCfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("us-east-1"),
		config.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(
			func(service, region string, options ...interface{}) (aws.Endpoint, error) {
				return aws.Endpoint{URL: endpoint}, nil
			},
		)),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "test")),
	)
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	rawDbClient := dynamodb.NewFromConfig(awsCfg)
	dbClient = &dynamodbclient.Client{Client: rawDbClient, TableName: tableName}

	// Create table
	_, err = dbClient.Client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: &tableName,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("GSI1_PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("GSI1_SK"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: aws.String("GSI1"),
				KeySchema: []types.KeySchemaElement{
					{AttributeName: aws.String("GSI1_PK"), KeyType: types.KeyTypeHash},
					{AttributeName: aws.String("GSI1_SK"), KeyType: types.KeyTypeRange},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
			},
		},
		BillingMode: types.BillingModePayPerRequest,
	})

	if err != nil {
		// Table might already exist, log and continue
		log.Printf("could not create table (may already exist): %v", err)
	} else {
		// Wait for table to become active
		waiter := dynamodb.NewTableExistsWaiter(dbClient.Client)
		err = waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: &tableName}, 5*time.Minute)
		if err != nil {
			log.Fatalf("wait for table exists failed, %v", err)
		}
	}

	// Run tests
	exitCode := m.Run()

	// Teardown: delete table
	_, err = dbClient.Client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: &tableName,
	})
	if err != nil {
		log.Fatalf("failed to delete table, %v", err)
	}

	os.Exit(exitCode)
}

func TestUnitOfWork_SaveAndGetUser(t *testing.T) {
	ctx := context.Background()
	uow := NewUnitOfWork(dbClient.Client, tableName)

	tenantID := uuid.New()
	user := &model.User{
		ID:        uuid.New(),
		TenantID:  tenantID,
		Email:     "uow-test@example.com",
		LastName:  "OfWork",
		GivenName: "Unit",
		IsEnabled: true,
	}

	// --- Save User ---
	txCtx, err := uow.Start(ctx)
	require.NoError(t, err)

	userRepo := uow.Users()
	err = userRepo.Save(txCtx, user)
	require.NoError(t, err)

	err = uow.Commit(txCtx)
	require.NoError(t, err)

	// --- Get User to verify ---
	// Use a new UoW to ensure we are reading committed data
	verifyUow := NewUnitOfWork(dbClient.Client, tableName)
	verifyTxCtx, err := verifyUow.Start(ctx)
	require.NoError(t, err)

	foundUser, err := verifyUow.Users().GetByEmail(verifyTxCtx, "uow-test@example.com", tenantID)
	require.NoError(t, err)
	require.NotNil(t, foundUser)
	assert.Equal(t, user.ID, foundUser.ID)
	assert.Equal(t, user.Email, foundUser.Email)
	assert.Equal(t, user.GivenName, foundUser.GivenName)

	// No need to commit a read-only transaction, can rollback
	err = verifyUow.Rollback(verifyTxCtx)
	require.NoError(t, err)

	// --- Cleanup ---
	cleanupUow := NewUnitOfWork(dbClient.Client, tableName)
	cleanupTxCtx, err := cleanupUow.Start(ctx)
	require.NoError(t, err)
	err = cleanupUow.Users().Delete(cleanupTxCtx, user.ID)
	require.NoError(t, err)
	err = cleanupUow.Commit(cleanupTxCtx)
	require.NoError(t, err)
}

func TestUnitOfWork_Rollback(t *testing.T) {
	ctx := context.Background()
	uow := NewUnitOfWork(dbClient.Client, tableName)

	user := &model.User{
		ID:       uuid.New(),
		TenantID: uuid.New(),
		Email:    "rollback-test@example.com",
	}

	// --- Try to Save User but Rollback ---
	txCtx, err := uow.Start(ctx)
	require.NoError(t, err)

	err = uow.Users().Save(txCtx, user)
	require.NoError(t, err)

	err = uow.Rollback(txCtx) // Key difference: Rollback instead of Commit
	require.NoError(t, err)

	// --- Verify User does NOT exist ---
	verifyUow := NewUnitOfWork(dbClient.Client, tableName)
	verifyTxCtx, err := verifyUow.Start(ctx)
	require.NoError(t, err)

	foundUser, err := verifyUow.Users().GetByID(verifyTxCtx, user.ID)
	require.NoError(t, err)
	assert.Nil(t, foundUser, "User should not be found after rollback")

	err = verifyUow.Rollback(verifyTxCtx)
	require.NoError(t, err)
}
