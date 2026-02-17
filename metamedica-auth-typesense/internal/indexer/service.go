package indexer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
	"github.com/typesense/typesense-go/typesense"
	"github.com/typesense/typesense-go/typesense/api"
)

type Service struct {
	client     *typesense.Client
	dispatcher *EventDispatcher
}

func NewService(url, apiKey string, dispatcher *EventDispatcher) *Service {
	client := typesense.NewClient(
		typesense.WithServer(url),
		typesense.WithAPIKey(apiKey),
	)
	return &Service{
		client:     client,
		dispatcher: dispatcher,
	}
}

func (s *Service) EnsureCollection(ctx context.Context) error {
	// Users Collection
	userSchema := &api.CollectionSchema{
		Name: "users",
		Fields: []api.Field{
			{Name: "id", Type: "string"},
			{Name: "email", Type: "string"},
			{Name: "first_name", Type: "string"},
			{Name: "last_name", Type: "string"},
			{Name: "tenant_id", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "image", Type: "string", Optional: &[]bool{true}[0]},
			{Name: "is_enabled", Type: "bool", Facet: &[]bool{true}[0]},
			{Name: "is_super_admin", Type: "bool", Facet: &[]bool{true}[0]},
			{Name: "is_email_verified", Type: "bool", Facet: &[]bool{true}[0]},
			{Name: "status", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "mfa_enabled", Type: "bool", Facet: &[]bool{true}[0], Optional: &[]bool{true}[0]},
			{Name: "role_ids", Type: "string[]", Facet: &[]bool{true}[0], Optional: &[]bool{true}[0]},
			{Name: "group_ids", Type: "string[]", Facet: &[]bool{true}[0], Optional: &[]bool{true}[0]},
			{Name: "fhir_user_reference", Type: "string", Optional: &[]bool{true}[0]},
			{Name: "primary_org_unit_reference", Type: "string", Optional: &[]bool{true}[0]},
			{Name: "last_login_at", Type: "string", Optional: &[]bool{true}[0]},
			{Name: "created_at", Type: "string"},
			{Name: "updated_at", Type: "string"},
		},
	}
	if _, err := s.client.Collection("users").Retrieve(ctx); err != nil {
		log.Println("Users collection not found, creating...")
		if _, err := s.client.Collections().Create(ctx, userSchema); err != nil {
			return err
		}
	} else {
		log.Println("Users collection exists, updating schema fields...")
		updateSchema := &api.CollectionUpdateSchema{
			Fields: userSchema.Fields,
		}
		if _, err := s.client.Collection("users").Update(ctx, updateSchema); err != nil {
			log.Printf("Note: Some fields might already exist or not be updatable: %v\n", err)
		}
	}

	// Tenants Collection
	tenantSchema := &api.CollectionSchema{
		Name: "tenants",
		Fields: []api.Field{
			{Name: "id", Type: "string"},
			{Name: "name", Type: "string"},
			{Name: "is_active", Type: "bool"},
			// Configs can be stored as JSON strings if detailed indexing isn't needed,
			// or flattened. For simplicity and since Typesense acts as a read replica,
			// we can index key fields and store the rest.
			// However, Typesense is schema-less by default for extra fields if enabled,
			// but we define schema for strictness on core fields.
		},
	}
	if _, err := s.client.Collection("tenants").Retrieve(ctx); err != nil {
		log.Println("Tenants collection not found, creating...")
		if _, err := s.client.Collections().Create(ctx, tenantSchema); err != nil {
			return err
		}
	}

	// Roles Collection
	roleSchema := &api.CollectionSchema{
		Name: "roles",
		Fields: []api.Field{
			{Name: "id", Type: "string"},
			{Name: "name", Type: "string"},
			{Name: "description", Type: "string", Optional: &[]bool{true}[0]}, // Optional logic
			{Name: "tenant_id", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "permissions", Type: "string[]"}, // Array of strings
		},
	}
	if _, err := s.client.Collection("roles").Retrieve(ctx); err != nil {
		log.Println("Roles collection not found, creating...")
		if _, err := s.client.Collections().Create(ctx, roleSchema); err != nil {
			return err
		}
	}

	// Groups Collection
	groupSchema := &api.CollectionSchema{
		Name: "groups",
		Fields: []api.Field{
			{Name: "id", Type: "string"},
			{Name: "name", Type: "string"},
			{Name: "description", Type: "string", Optional: &[]bool{true}[0]},
			{Name: "tenant_id", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "user_ids", Type: "string[]", Optional: &[]bool{true}[0]},
		},
	}
	if _, err := s.client.Collection("groups").Retrieve(ctx); err != nil {
		log.Println("Groups collection not found, creating...")
		if _, err := s.client.Collections().Create(ctx, groupSchema); err != nil {
			return err
		}
	}

	// Clients Collection
	clientSchema := &api.CollectionSchema{
		Name: "clients",
		Fields: []api.Field{
			{Name: "id", Type: "string"},
			{Name: "client_id", Type: "string"},
			{Name: "name", Type: "string"},
			{Name: "type", Type: "string"},
			{Name: "tenant_id", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "is_active", Type: "bool"},
			{Name: "trusted", Type: "bool"},
			{Name: "allowed_callback_urls", Type: "string[]", Optional: &[]bool{true}[0]},
			{Name: "allowed_origins", Type: "string[]", Optional: &[]bool{true}[0]},
		},
	}
	if _, err := s.client.Collection("clients").Retrieve(ctx); err != nil {
		log.Println("Clients collection not found, creating...")
		if _, err := s.client.Collections().Create(ctx, clientSchema); err != nil {
			return err
		}
	}

	// Audit Logs Collection
	auditLogSchema := &api.CollectionSchema{
		Name: "audit_logs",
		Fields: []api.Field{
			{Name: "id", Type: "string"},
			{Name: "tenant_id", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "actor_id", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "actor_type", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "action", Type: "string", Facet: &[]bool{true}[0]},
			{Name: "timestamp", Type: "int64"}, // For sorting/range queries
			{Name: "target_id", Type: "string", Optional: &[]bool{true}[0]},
			{Name: "target_type", Type: "string", Facet: &[]bool{true}[0], Optional: &[]bool{true}[0]},
			{Name: "source_ip", Type: "string", Optional: &[]bool{true}[0]},
			{Name: "details", Type: "string", Optional: &[]bool{true}[0]}, // Stored as JSON string
			{Name: "created_at", Type: "string"},                          // ISO string for display
		},
		DefaultSortingField: &[]string{"timestamp"}[0],
	}
	if _, err := s.client.Collection("audit_logs").Retrieve(ctx); err != nil {
		log.Println("Audit logs collection not found, creating...")
		if _, err := s.client.Collections().Create(ctx, auditLogSchema); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) ProcessEvent(ctx context.Context, body string) error {
	var envelope domain.EventEnvelope
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		return fmt.Errorf("failed to unmarshal event envelope: %w", err)
	}

	return s.dispatcher.Dispatch(ctx, envelope)
}
