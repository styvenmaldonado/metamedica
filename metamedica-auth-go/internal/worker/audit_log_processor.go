package worker

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

// AuditLogProcessor is a worker that processes audit log events from the outbox.
type AuditLogProcessor struct {
	uowFactory   repository.UnitOfWorkFactory
	auditRepo    repository.AuditLogRepository
	logger       *log.Logger
	signatureKey []byte
}

// NewAuditLogProcessor creates a new instance of AuditLogProcessor.
func NewAuditLogProcessor(uowf repository.UnitOfWorkFactory, auditRepo repository.AuditLogRepository, logger *log.Logger, signatureKey string) *AuditLogProcessor {
	return &AuditLogProcessor{
		uowFactory:   uowf,
		auditRepo:    auditRepo,
		logger:       logger,
		signatureKey: []byte(signatureKey),
	}
}

// Run starts the worker loop to process events.
func (p *AuditLogProcessor) Run(ctx context.Context) {
	p.logger.Println("Starting AuditLogProcessor worker...")
	// Ticker to periodically check for new events.
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Println("Stopping AuditLogProcessor worker...")
			return
		case <-ticker.C:
			if err := p.processEvents(ctx); err != nil {
				p.logger.Printf("Error processing audit log events: %v", err)
			}
		}
	}
}

func (p *AuditLogProcessor) processEvents(ctx context.Context) error {
	uow, err := p.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	// Note: We use a separate context for the transaction that might have a shorter timeout.
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}

	// Fetch pending audit log events
	events, err := uow.Outbox().GetUnpublished(txCtx, 10) // Process 10 at a time
	if err != nil {
		_ = uow.Rollback(txCtx)
		return apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if len(events) == 0 {
		_ = uow.Rollback(txCtx) // No-op if nothing to do
		return nil
	}

	p.logger.Printf("Found %d pending audit log events to process", len(events))

	var processedEvents []*model.OutboxEntry
	for _, event := range events {
		// Filter: Only process Audit Log events.
		// Other events are handled by the EventBridge publisher or other workers.
		if event.EventType != "AUDIT_LOG_CREATED" {
			// We skip it. We do NOT mark it as processed here, as other workers need to see it.
			// However, since we queried GetUnpublished, we are holding a "handle" to it.
			// Actually, GetUnpublished just reads.
			// If we don't process it, it remains unpublished. This is correct for this worker.
			continue
		}

		var auditLog model.AuditLog
		if err := json.Unmarshal(event.Payload, &auditLog); err != nil {
			p.logger.Printf("Error unmarshalling audit log payload for event %s: %v. Marking as FAILED.", event.ID, err)
			// Mark as failed and continue
			if markErr := uow.Outbox().MarkAsPublished(txCtx, event.AggregateID.String(), event.SK); markErr != nil {
				p.logger.Printf("FATAL: Could not mark event %s as FAILED: %v", event.ID, markErr)
			}
			continue
		}

		// Verify the signature
		canonicalString := auditLog.CanonicalString()
		isValid := crypto.Verify([]byte(canonicalString), auditLog.Signature, p.signatureKey)

		if !isValid {
			// This is a critical security event. The log may have been tampered with.
			p.logger.Printf("CRITICAL: Audit log signature validation FAILED for log ID %s. The log may have been tampered with. Discarding.", auditLog.ID)
			// Mark as processed to prevent requeueing a poisoned message, but do not save it.
			processedEvents = append(processedEvents, event)
			continue // Move to the next event
		}

		// Save the audit log to its final destination (DynamoDB)
		if err := p.auditRepo.Save(ctx, &auditLog); err != nil {
			p.logger.Printf("Error saving audit log %s to destination: %v. Will retry.", auditLog.ID, err)
			// We don't mark as failed, so it will be retried in the next tick.
			continue
		}

		processedEvents = append(processedEvents, event)
	}

	// Mark all successfully processed events as "PROCESSED"
	if len(processedEvents) > 0 {
		for _, event := range processedEvents {
			if err := uow.Outbox().MarkAsPublished(txCtx, event.AggregateID.String(), event.SK); err != nil {
				_ = uow.Rollback(txCtx)
				p.logger.Printf("FATAL: Could not mark event %s as PROCESSED: %v", event.ID, err)
				return apperror.NewAppError(err, apperror.ErrCodeDBSave)
			}
		}
	}

	if err := uow.Commit(txCtx); err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
	}

	p.logger.Printf("Successfully processed %d audit log events.", len(processedEvents))

	return nil
}
