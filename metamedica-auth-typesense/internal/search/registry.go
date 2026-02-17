package search

import "fmt"

// ResourceConfig defines how a public resource maps to Typesense
type ResourceConfig struct {
	CollectionName string
	SearchFields   []string
	FacetFields    []string
	TitleField     string
	SubtitleField  string
}

// SchemaRegistry is the central map of supported resources
var SchemaRegistry = map[string]ResourceConfig{
	"users": {
		CollectionName: "users",
		SearchFields:   []string{"first_name", "last_name", "email"},
		FacetFields:    []string{"status", "is_enabled", "is_super_admin", "is_email_verified", "mfa_enabled", "role_ids", "group_ids"},
		TitleField:     "first_name",
		SubtitleField:  "email",
	},
	"tenants": {
		CollectionName: "tenants",
		SearchFields:   []string{"name"},
		FacetFields:    []string{"is_active"},
		TitleField:     "name",
	},
	"roles": {
		CollectionName: "roles",
		SearchFields:   []string{"name", "description"},
		FacetFields:    []string{},
		TitleField:     "name",
	},
	"groups": {
		CollectionName: "groups",
		SearchFields:   []string{"name", "description"},
		FacetFields:    []string{},
		TitleField:     "name",
	},
	"clients": {
		CollectionName: "clients",
		SearchFields:   []string{"name", "client_id"},
		FacetFields:    []string{"type", "is_active"},
		TitleField:     "name",
		SubtitleField:  "client_id",
	},
}

// GetResourceConfig safely retrieves config or returns error
func GetResourceConfig(resourceName string) (ResourceConfig, error) {
	config, ok := SchemaRegistry[resourceName]
	if !ok {
		return ResourceConfig{}, fmt.Errorf("unknown resource: %s", resourceName)
	}
	return config, nil
}
