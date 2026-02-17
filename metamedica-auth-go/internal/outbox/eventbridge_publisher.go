package outbox

import (
	"context"

	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	ebtypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	ebclient "github.com/metamedica/metamedica-auth-go/internal/client/eventbridge"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

const eventSource = "com.metamedica.auth"

// EventBridgeOutboxPublisher is responsible for reading from the Outbox and publishing to EventBridge.
type EventBridgeOutboxPublisher struct {
	outboxRepo repository.OutboxRepository
	ebClient   *ebclient.Client
}

// NewEventBridgeOutboxPublisher creates a new EventBridgeOutboxPublisher.
func NewEventBridgeOutboxPublisher(outboxRepo repository.OutboxRepository, ebClient *ebclient.Client) *EventBridgeOutboxPublisher {
	return &EventBridgeOutboxPublisher{
		outboxRepo: outboxRepo,
		ebClient:   ebClient,
	}
}

// PublishEvents continuously or periodically checks the outbox for unpublished events
// and sends them to EventBridge.
func (p *EventBridgeOutboxPublisher) PublishEvents(ctx context.Context, interval time.Duration, batchSize int) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("EventBridge outbox publisher stopped.")
			return
		case <-ticker.C:
			p.processOutbox(ctx, batchSize)
		}
	}
}

func (p *EventBridgeOutboxPublisher) processOutbox(ctx context.Context, batchSize int) {
	entries, err := p.outboxRepo.GetUnpublished(ctx, batchSize)
	if err != nil {
		log.Printf("Error getting unpublished outbox entries: %v", err)
		return
	}

	if len(entries) == 0 {
		return
	}

	for _, entry := range entries {
		// Send event to EventBridge
		_, err := p.ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
			Entries: []ebtypes.PutEventsRequestEntry{
				{
					Source:       aws.String(eventSource),
					DetailType:   aws.String(entry.EventType),
					Detail:       aws.String(string(entry.Payload)),
					EventBusName: aws.String(p.ebClient.EventBusName),
					Time:         aws.Time(entry.OccurredAt),
				},
			},
		})

		if err != nil {
			log.Printf("Error sending outbox event %s to EventBridge: %v", entry.ID, err)
			// Depending on error, might retry or let the next tick handle it.
			continue
		}

		// Mark as published using the full key for efficiency
		pk := fmt.Sprintf("OUTBOX#%s", entry.ID.String())
		if entry.SK == "" {
			log.Printf("Error: outbox entry %s is missing SK, cannot mark as published", entry.ID)
			continue
		}

		err = p.outboxRepo.MarkAsPublished(ctx, pk, entry.SK)
		if err != nil {
			log.Printf("Error marking outbox event %s as published: %v", entry.ID, err)
			// This is critical. If we sent but failed to mark, it will be resent.
			// Needs robust error handling.
		}
	}

	log.Printf("Published %d outbox events to EventBridge", len(entries))
}
