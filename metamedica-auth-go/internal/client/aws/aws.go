package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	appconfig "github.com/metamedica/metamedica-auth-go/internal/config"
)

// GetAWSConfig loads an AWS configuration based on the application's settings.
// It supports a custom endpoint for local development (e.g., with LocalStack).
func GetAWSConfig(ctx context.Context, appCfg *appconfig.Config) (aws.Config, error) {
	configOptions := []func(*config.LoadOptions) error{
		config.WithRegion(appCfg.AWSRegion),
	}

	if appCfg.AWSEndpoint != "" {
		// Custom endpoint resolver for local development
		customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			return aws.Endpoint{
				URL:           appCfg.AWSEndpoint,
				SigningRegion: region,
				Source:        aws.EndpointSourceCustom,
			}, nil
		})
		configOptions = append(configOptions, config.WithEndpointResolverWithOptions(customResolver))

		// For local development with LocalStack, use dummy credentials
		configOptions = append(configOptions, config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")))
	}

	// Load default AWS config
	return config.LoadDefaultConfig(ctx, configOptions...)
}
