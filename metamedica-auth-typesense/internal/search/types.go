package search

// UnifiedSearchRequest defines the structure for the single endpoint POST /search
type UnifiedSearchRequest struct {
	Scope       Scope           `json:"scope"`
	GlobalQuery string          `json:"global_query"`
	Resources   []ResourceQuery `json:"resources"`
}

type Scope struct {
	TenantID string `json:"tenant_id"`
}

type ResourceQuery struct {
	Name    string                 `json:"name"` // "users", "roles", etc.
	Mode    string                 `json:"mode"` // "list" or "facet"
	Q       string                 `json:"q"`    // Optional override
	Filters map[string]interface{} `json:"filters"`
	Fields  []string               `json:"fields"` // GraphQL-lite field selection
	Page    int                    `json:"page"`
	PerPage int                    `json:"per_page"`
}

// UnifiedSearchResponse defines the optimized UX response
type UnifiedSearchResponse struct {
	Meta    Meta              `json:"meta"`
	Results map[string]Result `json:"results"`
}

type Meta struct {
	ProcessingTimeMS int64  `json:"processing_time_ms"`
	GlobalQuery      string `json:"global_query"`
}

type Result struct {
	Data       []interface{}      `json:"data"`
	Pagination Pagination         `json:"pagination"`
	Facets     map[string][]Facet `json:"facets"`
}

type Pagination struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalHits  int `json:"total_hits"`
	TotalPages int `json:"total_pages"`
}

type Facet struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}
