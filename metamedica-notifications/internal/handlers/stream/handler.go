package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"metamedica-notifications/domain"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/eventbridge"
	"github.com/aws/aws-xray-sdk-go/xray"
)

func Handler(ctx context.Context, event events.DynamoDBEvent) (events.DynamoDBEventResponse, error) {
	fmt.Printf("Stream Handler: Entered with %d records\n", len(event.Records))
	batchItemFailures := []events.DynamoDBBatchItemFailure{}
	sess := session.Must(session.NewSession())
	config := aws.NewConfig()
	if endpoint := os.Getenv("EVENTBRIDGE_ENDPOINT"); endpoint != "" {
		config.WithEndpoint(endpoint)
	}
	ebClient := eventbridge.New(sess, config)
	xray.AWS(ebClient.Client)
	eventBusName := os.Getenv("EVENT_BUS_NAME")

	for _, record := range event.Records {
		// Wrap processing in a function to handle individual errors
		if err := processRecord(ctx, record, ebClient, eventBusName); err != nil {
			fmt.Printf("Failed to process record %s: %v\n", record.EventID, err)
			batchItemFailures = append(batchItemFailures, events.DynamoDBBatchItemFailure{
				ItemIdentifier: record.Change.SequenceNumber,
			})
		}
	}

	return events.DynamoDBEventResponse{
		BatchItemFailures: batchItemFailures,
	}, nil
}

func processRecord(ctx context.Context, record events.DynamoDBEventRecord, ebClient *eventbridge.EventBridge, eventBusName string) error {
	fmt.Printf("Stream: Processing record %s, EventName: %s\n", record.EventID, record.EventName)
	if record.EventName != "INSERT" {
		fmt.Println("Stream: Skipping non-INSERT event")
		return nil
	}

	// Check if it is a Notification (SK starts with NOTIF#)
	sk, ok := record.Change.NewImage["SK"]
	log.Printf("Stream: SK present: %v, DataType: %d, Value: %s", ok, sk.DataType(), sk.String())

	if !ok || sk.DataType() != events.DataTypeString || len(sk.String()) < 6 || sk.String()[:6] != "NOTIF#" {
		fmt.Println("Stream: Skipping non-Notification item")
		return nil
	}

	// Extraction
	userID := record.Change.NewImage["PK"].String()[5:]  // Remove USER#
	notifID := record.Change.NewImage["SK"].String()[6:] // Remove NOTIF#
	nType := record.Change.NewImage["Type"].String()

	// Extract Optional Fields
	var resourceID *string
	if rID, ok := record.Change.NewImage["ResourceID"]; ok && rID.DataType() == events.DataTypeString {
		val := rID.String()
		resourceID = &val
	}
	var resourceType *string
	if rt, ok := record.Change.NewImage["ResourceType"]; ok && rt.DataType() == events.DataTypeString {
		val := rt.String()
		resourceType = &val
	}
	var groupID *string
	if gid, ok := record.Change.NewImage["GroupID"]; ok && gid.DataType() == events.DataTypeString {
		val := gid.String()
		groupID = &val
	}

	// Extract Channels
	var channels []domain.NotificationChannel
	if chList, ok := record.Change.NewImage["Channels"]; ok {
		for _, ch := range chList.List() {
			channels = append(channels, domain.NotificationChannel(ch.String()))
		}
	}

	// Content
	contentMap := record.Change.NewImage["Content"].Map()
	title := ""
	if t, ok := contentMap["Title"]; ok {
		title = t.String()
	}
	body := ""
	if b, ok := contentMap["Body"]; ok {
		body = b.String()
	}
	link := ""
	if l, ok := contentMap["Link"]; ok {
		link = l.String()
	}
	imageURL := ""
	if img, ok := contentMap["ImageURL"]; ok {
		imageURL = img.String()
	}

	// Extract Priority
	priority := 0
	if p, ok := record.Change.NewImage["Priority"]; ok {
		// DynamoDB Numbers are strings in the Stream Event
		if val, err := p.Integer(); err == nil {
			priority = int(val)
		}
	}

	type NotificationEvent struct {
		UserID         string                       `json:"user_id"`
		NotificationID string                       `json:"notification_id"`
		ResourceID     *string                      `json:"resource_id"`
		ResourceType   *string                      `json:"resource_type"`
		GroupID        *string                      `json:"group_id"`
		Type           string                       `json:"type"`
		Priority       int                          `json:"priority"`
		Channels       []domain.NotificationChannel `json:"channels"`
		Content        domain.Payload               `json:"content"`
	}

	payload := NotificationEvent{
		UserID:         userID,
		NotificationID: notifID,
		ResourceID:     resourceID,
		ResourceType:   resourceType,
		GroupID:        groupID,
		Type:           nType,
		Priority:       priority,
		Channels:       channels,
		Content:        domain.Payload{Title: title, Body: body, Link: link, ImageURL: imageURL},
	}

	msgBody, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	fmt.Printf("Stream: Sending event to %s... Payload: %s\n", *ebClient.Config.Endpoint, string(msgBody))
	_, err = ebClient.PutEvents(&eventbridge.PutEventsInput{
		Entries: []*eventbridge.PutEventsRequestEntry{
			{
				EventBusName: aws.String(eventBusName),
				Source:       aws.String("com.metamedica.notifications"),
				DetailType:   aws.String("NotificationCreated"),
				Detail:       aws.String(string(msgBody)),
			},
		},
	})
	if err != nil {
		fmt.Printf("Stream: PutEvents failed: %v\n", err)
		return fmt.Errorf("failed to put event to EventBridge: %w", err)
	}
	fmt.Println("Stream: PutEvents successful")

	return nil
}
