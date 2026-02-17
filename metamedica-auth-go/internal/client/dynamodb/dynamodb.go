package dynamodb

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	awsconfig "github.com/metamedica/metamedica-auth-go/internal/client/aws"
	"github.com/metamedica/metamedica-auth-go/internal/config"
)

// Client wraps the DynamoDB client.
type Client struct {
	*dynamodb.Client
	TableName string
}

// New creates and returns a new DynamoDB client.
func New(cfg *config.Config) (*Client, error) {
	awsCfg, err := awsconfig.GetAWSConfig(context.TODO(), cfg)
	if err != nil {
		log.Printf("Failed to load AWS configuration for DynamoDB: %v", err)
		return nil, err
	}

	dynamoClient := dynamodb.NewFromConfig(awsCfg)

	log.Println("DynamoDB client created successfully")
	return &Client{
		Client:    dynamoClient,
		TableName: cfg.DynamoDBTableName,
	}, nil
}
