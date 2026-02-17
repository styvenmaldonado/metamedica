package ses

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

type MailSender interface {
	SendEmail(ctx context.Context, to, subject, body string) error
}

type SESConfig struct {
	SenderEmail string
}

type SESSender struct {
	client *sesv2.Client
	cfg    SESConfig
}

func NewSESSender(client *sesv2.Client, cfg SESConfig) *SESSender {
	return &SESSender{
		client: client,
		cfg:    cfg,
	}
}

func (s *SESSender) SendEmail(ctx context.Context, to, subject, body string) error {
	input := &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(s.cfg.SenderEmail),
		Destination: &types.Destination{
			ToAddresses: []string{to},
		},
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{
					Data: aws.String(subject),
				},
				Body: &types.Body{
					Html: &types.Content{
						Data: aws.String(body),
					},
				},
			},
		},
	}

	_, err := s.client.SendEmail(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to send email via SES: %w", err)
	}

	return nil
}

type MockSender struct{}

func NewMockSender() *MockSender {
	return &MockSender{}
}

func (s *MockSender) SendEmail(ctx context.Context, to, subject, body string) error {
	log.Printf("[MOCK SES] Email would be sent to: %s with subject: %s", to, subject)
	return nil
}
