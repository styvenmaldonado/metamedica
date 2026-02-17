package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"

	"github.com/google/uuid"
)

type logAuditorService struct {
	uowFactory     repository.UnitOfWorkFactory
	signatureKey   []byte
	masterTenantID string
}

// NewLogAuditorService now accepts the UnitOfWorkFactory and the signature key
func NewLogAuditorService(uowf repository.UnitOfWorkFactory, signatureKey string, masterTenantID string) LogAuditorService {
	return &logAuditorService{
		uowFactory:     uowf,
		signatureKey:   []byte(signatureKey),
		masterTenantID: masterTenantID,
	}
}

func (s *logAuditorService) NewLogEntry(ctx context.Context) AuditBuilder {
	log := &model.AuditLog{
		ID:        uuid.NewString(),
		Timestamp: time.Now().UTC(),
		Details:   make(map[string]interface{}),
	}
	return &auditBuilder{
		ctx:          ctx,
		uowFactory:   s.uowFactory,
		log:          log,
		signatureKey: s.signatureKey,
	}
}

func (s *logAuditorService) FindLogs(ctx context.Context, filters repository.FindAuditLogsFilters) ([]*model.AuditLog, error) {
	// Security Check: Tenant Isolation
	actor := domain.GetActorFromContext(ctx)

	// If NOT Master Tenant, restrict query to Actor's TenantID
	if actor.TenantID.String() != s.masterTenantID {
		// Overwrite any requested TenantID filter with the actor's actual TenantID
		filters.TenantID = actor.TenantID.String()
	}
	// If Master Tenant, allow whatever is in filters.TenantID (specific tenant or empty for all)

	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}

	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer uow.Rollback(txCtx) // Defer rollback for safety, commit will override

	logs, err := uow.AuditLogs().Find(txCtx, filters)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}

	// No need to commit a read-only transaction
	return logs, nil
}

type auditBuilder struct {
	ctx          context.Context
	uowFactory   repository.UnitOfWorkFactory
	log          *model.AuditLog
	signatureKey []byte
}

func (b *auditBuilder) WithActor(id string, actorType domain.ActorType) AuditBuilder {
	b.log.ActorID = id
	b.log.ActorType = actorType
	return b
}

func (b *auditBuilder) WithTenant(tenantID string) AuditBuilder {
	b.log.TenantID = tenantID
	return b
}

func (b *auditBuilder) WithAction(action model.AuditAction) AuditBuilder {
	b.log.Action = action
	return b
}

func (b *auditBuilder) WithTarget(id string, targetType string) AuditBuilder {
	b.log.TargetID = id
	b.log.TargetType = targetType
	return b
}

func (b *auditBuilder) WithSourceIP(ip string) AuditBuilder {
	b.log.SourceIP = ip
	return b
}

func (b *auditBuilder) WithDetails(details map[string]interface{}) AuditBuilder {
	for k, v := range details {
		b.log.Details[k] = v
	}
	return b
}

// Record signs the audit log then writes it to the outbox table.
func (b *auditBuilder) Record() error {
	uow, err := b.uowFactory.New(b.ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}

	txCtx, err := uow.Start(b.ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}

	var appErr *apperror.AppError
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// Generate signature from the canonical representation of the log.
	canonicalString := b.log.CanonicalString()
	b.log.Signature = crypto.Sign([]byte(canonicalString), b.signatureKey)

	logPayload, err := json.Marshal(b.log)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeInternal) // Using a generic error code
		return appErr
	}

	outboxEvent := &model.OutboxEntry{
		ID:         uuid.New(),
		EventType:  "AUDIT_LOG_CREATED",
		Payload:    logPayload,
		OccurredAt: time.Now().UTC(),
	}

	if err := uow.Outbox().Save(txCtx, outboxEvent); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return appErr
	}

	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return appErr
	}

	return nil
}
