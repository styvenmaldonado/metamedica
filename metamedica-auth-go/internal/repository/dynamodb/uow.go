package dynamodb

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

// transactionManager holds the state of a single DynamoDB transaction.
type transactionManager struct {
	mu    sync.Mutex
	items []*types.TransactWriteItem
}

// addTx adds a new write operation to the transaction.
func (tm *transactionManager) addTx(item *types.TransactWriteItem) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.items = append(tm.items, item)
}

// clear resets the transaction, discarding all pending operations.
func (tm *transactionManager) clear() {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.items = nil
}

// DynamoDBUnitOfWork implements the UnitOfWork interface for DynamoDB.
type DynamoDBUnitOfWork struct {
	dbClient *dynamodb.Client
	txm      *transactionManager

	// Repositories managed by this UoW
	userRepo        *DynamoDBUserRepository
	outboxRepo      *DynamoDBOutputboxRepository
	tenantRepo      *DynamoDBTenantRepository
	roleRepo        *DynamoDBRoleRepository
	clientRepo      *DynamoDBClientRepository
	consentRepo     *DynamoDBConsentRepository
	groupRepo       repository.GroupRepository
	auditLogRepo    repository.AuditLogRepository
}

// NewUnitOfWork creates a new DynamoDBUnitOfWork.
func NewUnitOfWork(dbClient *dynamodb.Client, tableName string) repository.UnitOfWork {
	txm := &transactionManager{
		items: make([]*types.TransactWriteItem, 0),
	}

	uow := &DynamoDBUnitOfWork{
		dbClient: dbClient,
		txm:      txm,
	}
	// The repositories need a reference to the transaction manager
	uow.userRepo = NewDynamoDBUserRepository(dbClient, txm, tableName)
	uow.outboxRepo = NewDynamoDBOutputboxRepository(dbClient, txm, tableName)
	uow.tenantRepo = NewDynamoDBTenantRepository(dbClient, txm, tableName)
	uow.roleRepo = NewDynamoDBRoleRepository(dbClient, txm, uow.userRepo, tableName)
	uow.clientRepo = NewDynamoDBClientRepository(dbClient, txm, tableName)
	uow.consentRepo = NewDynamoDBConsentRepository(dbClient, txm, tableName)
	uow.groupRepo = NewGroupRepository(dbClient, tableName)
	uow.auditLogRepo = NewAuditLogRepository(dbClient, tableName)
	return uow
}

// Start begins a new transactional session.
func (u *DynamoDBUnitOfWork) Start(ctx context.Context) (context.Context, error) {
	u.txm.clear()
	return ctx, nil
}

// Commit completes the transactional session, persisting all changes atomically.
func (u *DynamoDBUnitOfWork) Commit(ctx context.Context) error {
	u.txm.mu.Lock()
	defer u.txm.mu.Unlock()

	if len(u.txm.items) == 0 {
		log.Println("DynamoDBUnitOfWork: Commit (no operations to commit)")
		return nil
	}

	// DynamoDB has a limit of 100 items per transaction.
	if len(u.txm.items) > 100 {
		return fmt.Errorf("transaction exceeds the maximum of 100 items")
	}

	log.Printf("DynamoDBUnitOfWork: Committing %d transaction items", len(u.txm.items))

	// Convert slice of pointers to slice of values
	writeItems := make([]types.TransactWriteItem, len(u.txm.items))
	for i, item := range u.txm.items {
		writeItems[i] = *item
	}

	_, err := u.dbClient.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: writeItems,
	})

	if err != nil {
		log.Printf("DynamoDBUnitOfWork: Commit failed: %v", err)
		// Attempt to rollback/clear on failure
		u.txm.items = nil
		return fmt.Errorf("transaction commit failed: %w", err)
	}

	u.txm.items = nil // Clear items on successful commit
	log.Println("DynamoDBUnitOfWork: Commit successful")
	return nil
}

// Rollback aborts the transactional session, discarding all changes.
func (u *DynamoDBUnitOfWork) Rollback(ctx context.Context) error {
	log.Println("DynamoDBUnitOfWork: Rollback")
	u.txm.clear()
	return nil
}

// Users returns the UserRepository instance for this UnitOfWork.
func (u *DynamoDBUnitOfWork) Users() repository.UserRepository {
	return u.userRepo
}

// Outbox returns the OutboxRepository instance for this UnitOfWork.
func (u *DynamoDBUnitOfWork) Outbox() repository.OutboxRepository {
	return u.outboxRepo
}

// Tenants returns the TenantRepository instance for this UnitOfWork.
func (u *DynamoDBUnitOfWork) Tenants() repository.TenantRepository {
	return u.tenantRepo
}

// Roles returns the RoleRepository instance for this UnitOfWork.
func (u *DynamoDBUnitOfWork) Roles() repository.RoleRepository {
	return u.roleRepo
}

func (u *DynamoDBUnitOfWork) Clients() repository.ClientRepository {
	return u.clientRepo
}

func (u *DynamoDBUnitOfWork) Consents() repository.ConsentRepository {
	return u.consentRepo
}

// Groups returns the GroupRepository instance for this UnitOfWork.
func (u *DynamoDBUnitOfWork) Groups() repository.GroupRepository {
	return u.groupRepo
}

// AuditLogs returns the AuditLogRepository instance for this UnitOfWork.
func (u *DynamoDBUnitOfWork) AuditLogs() repository.AuditLogRepository {
	return u.auditLogRepo
}
