package eventbridge

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	awsconfig "github.com/metamedica/metamedica-auth-go/internal/client/aws"
	"github.com/metamedica/metamedica-auth-go/internal/config"
)

// Client wraps the EventBridge client.
type Client struct {
	*eventbridge.Client
	EventBusName string
}

// New creates and returns a new EventBridge client.
func New(cfg *config.Config) (*Client, error) {
	awsCfg, err := awsconfig.GetAWSConfig(context.Background(), cfg)
	if err != nil {
		return nil, err
	}

	ebClient := eventbridge.NewFromConfig(awsCfg)

	log.Println("EventBridge client connected successfully")
	return &Client{
		Client:       ebClient,
		EventBusName: cfg.EventBusName,
	}, nil
}
