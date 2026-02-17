package search

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/typesense/typesense-go/typesense"
	"github.com/typesense/typesense-go/typesense/api"
)

type Service struct {
	client *typesense.Client
}

type SearchOptions struct {
	FilterBy string
	SortBy   string
	Page     int
	PerPage  int
	Offset   int
	Limit    int
}

func NewService(url, apiKey string) *Service {
	client := typesense.NewClient(
		typesense.WithServer(url),
		typesense.WithAPIKey(apiKey),
	)
	return &Service{client: client}
}

// Helper for Single Search Optimization
func (s *Service) singleSearch(ctx context.Context, resQuery ResourceQuery, globalQuery string, scope Scope) (Result, error) {
	config, err := GetResourceConfig(resQuery.Name)
	if err != nil {
		return Result{}, err
	}

	q := globalQuery
	if resQuery.Q != "" {
		q = resQuery.Q
	}
	if q == "" {
		q = "*"
	}

	// Construct Filters (same logic as MultiSearch but for single)
	filterString := ""
	if scope.TenantID != "" {
		if config.CollectionName == "tenants" {
			filterString = fmt.Sprintf("id:=%s", scope.TenantID)
		} else {
			filterString = fmt.Sprintf("(tenant_id:=%s || tenant_id:=global)", scope.TenantID)
		}
	} else if resQuery.Filters["tenant_id"] != nil {
		if config.CollectionName == "tenants" {
			filterString = fmt.Sprintf("id:=%s", resQuery.Filters["tenant_id"])
		} else {
			filterString = fmt.Sprintf("(tenant_id:=%v || tenant_id:=global)", resQuery.Filters["tenant_id"])
		}
	}

	for k, v := range resQuery.Filters {
		if k == "tenant_id" {
			continue
		}
		if filterString != "" {
			filterString += " && "
		}

		switch val := v.(type) {
		case []interface{}:
			strParts := make([]string, len(val))
			for i, item := range val {
				strParts[i] = fmt.Sprintf("%v", item)
			}
			filterString += fmt.Sprintf("%s:=[%s]", k, strings.Join(strParts, ","))
		case []string:
			filterString += fmt.Sprintf("%s:=[%s]", k, strings.Join(val, ","))
		case bool:
			filterString += fmt.Sprintf("%s:=%t", k, val)
		default:
			filterString += fmt.Sprintf("%s:=%v", k, v)
		}
	}

	log.Printf("Final Filter String for %s: %s", resQuery.Name, filterString)

	queryBy := ""
	for j, f := range config.SearchFields {
		if j > 0 {
			queryBy += "," + f
		} else {
			queryBy = f
		}
	}

	// Params
	searchParams := &api.SearchCollectionParams{
		Q:        q,
		QueryBy:  queryBy,
		FilterBy: &filterString,
	}
	// Pagination
	page := 1
	if resQuery.Page > 0 {
		page = resQuery.Page
		searchParams.Page = &page
	}
	perPage := 20
	if resQuery.PerPage > 0 {
		perPage = resQuery.PerPage
		searchParams.PerPage = &perPage
	}

	// Exec
	result, err := s.client.Collection(config.CollectionName).Documents().Search(ctx, searchParams)
	if err != nil {
		return Result{}, err
	}

	hits := s.extractHits(result)
	found := 0
	if result.Found != nil {
		found = *result.Found
	}
	totalPages := 0
	if perPage > 0 {
		totalPages = (found + perPage - 1) / perPage
	}

	return Result{
		Data: convertToInterfaceSlice(hits),
		Pagination: Pagination{
			Page:       page,
			PerPage:    perPage,
			TotalHits:  found,
			TotalPages: totalPages,
		},
		Facets: make(map[string][]Facet), // Todo: extract facets if needed
	}, nil
}

func (s *Service) SearchUsers(ctx context.Context, query string, opts SearchOptions) ([]map[string]interface{}, error) {
	searchParameters := &api.SearchCollectionParams{
		Q:        query,
		QueryBy:  "first_name,last_name,email",
		FilterBy: &opts.FilterBy,
		SortBy:   &opts.SortBy,
	}
	if opts.Page > 0 {
		searchParameters.Page = &opts.Page
	}
	if opts.PerPage > 0 {
		searchParameters.PerPage = &opts.PerPage
	}
	// Typesense uses either Page/PerPage OR Offset/Limit. Prioritize Page/PerPage if set.
	if opts.Page == 0 && opts.Offset >= 0 {
		searchParameters.Offset = &opts.Offset
	}
	if opts.PerPage == 0 && opts.Limit > 0 {
		searchParameters.Limit = &opts.Limit
	}

	result, err := s.client.Collection("users").Documents().Search(ctx, searchParameters)
	if err != nil {
		return nil, err
	}

	hits := make([]map[string]interface{}, len(*result.Hits))
	for i, hit := range *result.Hits {
		hits[i] = *hit.Document
	}

	return hits, nil
}

func (s *Service) SearchTenants(ctx context.Context, query string, opts SearchOptions) ([]map[string]interface{}, error) {
	searchParameters := &api.SearchCollectionParams{
		Q:        query,
		QueryBy:  "name",
		FilterBy: &opts.FilterBy,
		SortBy:   &opts.SortBy,
	}
	s.applyPagination(searchParameters, opts)

	result, err := s.client.Collection("tenants").Documents().Search(ctx, searchParameters)
	if err != nil {
		return nil, err
	}

	return s.extractHits(result), nil
}

func (s *Service) SearchRoles(ctx context.Context, query string, opts SearchOptions) ([]map[string]interface{}, error) {
	searchParameters := &api.SearchCollectionParams{
		Q:        query,
		QueryBy:  "name,description",
		FilterBy: &opts.FilterBy,
		SortBy:   &opts.SortBy,
	}
	s.applyPagination(searchParameters, opts)

	result, err := s.client.Collection("roles").Documents().Search(ctx, searchParameters)
	if err != nil {
		return nil, err
	}

	return s.extractHits(result), nil
}

func (s *Service) SearchGroups(ctx context.Context, query string, opts SearchOptions) ([]map[string]interface{}, error) {
	searchParameters := &api.SearchCollectionParams{
		Q:        query,
		QueryBy:  "name,description",
		FilterBy: &opts.FilterBy,
		SortBy:   &opts.SortBy,
	}
	s.applyPagination(searchParameters, opts)

	result, err := s.client.Collection("groups").Documents().Search(ctx, searchParameters)
	if err != nil {
		return nil, err
	}

	return s.extractHits(result), nil
}

func (s *Service) SearchClients(ctx context.Context, query string, opts SearchOptions) ([]map[string]interface{}, error) {
	searchParameters := &api.SearchCollectionParams{
		Q:        query,
		QueryBy:  "name,client_id,type",
		FilterBy: &opts.FilterBy,
		SortBy:   &opts.SortBy,
	}
	s.applyPagination(searchParameters, opts)

	result, err := s.client.Collection("clients").Documents().Search(ctx, searchParameters)
	if err != nil {
		return nil, err
	}

	return s.extractHits(result), nil
}

func (s *Service) applyPagination(params *api.SearchCollectionParams, opts SearchOptions) {
	if opts.Page > 0 {
		params.Page = &opts.Page
	}
	if opts.PerPage > 0 {
		params.PerPage = &opts.PerPage
	}
	if opts.Page == 0 && opts.Offset >= 0 {
		params.Offset = &opts.Offset
	}
	if opts.PerPage == 0 && opts.Limit > 0 {
		params.Limit = &opts.Limit
	}
}

func (s *Service) extractHits(result *api.SearchResult) []map[string]interface{} {
	if result.Hits == nil {
		return []map[string]interface{}{}
	}
	hits := make([]map[string]interface{}, len(*result.Hits))
	for i, hit := range *result.Hits {
		hits[i] = *hit.Document
	}
	return hits
}

func (s *Service) GetTenantHierarchy(ctx context.Context, tenantID string) (map[string]interface{}, error) {
	// Define common per_page limit for children
	perPage := 5
	q := "*"

	searchRequests := []api.MultiSearchCollectionParameters{
		{
			Collection: "tenants",
			Q:          &q,
			FilterBy:   &[]string{fmt.Sprintf("id:=%s", tenantID)}[0],
		},
		{
			Collection: "users",
			Q:          &q,
			FilterBy:   &[]string{fmt.Sprintf("tenant_id:=%s", tenantID)}[0],
			PerPage:    &perPage,
		},
		{
			Collection: "roles",
			Q:          &q,
			FilterBy:   &[]string{fmt.Sprintf("tenant_id:=%s", tenantID)}[0],
			PerPage:    &perPage,
		},
		{
			Collection: "groups",
			Q:          &q,
			FilterBy:   &[]string{fmt.Sprintf("tenant_id:=%s", tenantID)}[0],
			PerPage:    &perPage,
		},
		{
			Collection: "clients",
			Q:          &q,
			FilterBy:   &[]string{fmt.Sprintf("tenant_id:=%s", tenantID)}[0],
			PerPage:    &perPage,
		},
	}

	result, err := s.client.MultiSearch.Perform(ctx, &api.MultiSearchParams{}, api.MultiSearchSearchesParameter{Searches: searchRequests})
	if err != nil {
		return nil, err
	}

	if len(result.Results) < 5 {
		return nil, fmt.Errorf("incomplete multi-search results")
	}

	// Helper to safely extract hits
	extract := func(res api.SearchResult) []map[string]interface{} {
		return s.extractHits(&res)
	}

	response := map[string]interface{}{
		"tenant":  nil,
		"users":   map[string]interface{}{"count": result.Results[1].Found, "hits": extract(result.Results[1])},
		"roles":   map[string]interface{}{"count": result.Results[2].Found, "hits": extract(result.Results[2])},
		"groups":  map[string]interface{}{"count": result.Results[3].Found, "hits": extract(result.Results[3])},
		"clients": map[string]interface{}{"count": result.Results[4].Found, "hits": extract(result.Results[4])},
	}

	// Extract Tenant
	tenantHits := extract(result.Results[0])
	if len(tenantHits) > 0 {
		response["tenant"] = tenantHits[0]
	}

	return response, nil
}

// UnifiedSearch executes the search request by iterating single searches
func (s *Service) UnifiedSearch(ctx context.Context, req UnifiedSearchRequest) (*UnifiedSearchResponse, error) {
	response := &UnifiedSearchResponse{
		Meta: Meta{
			GlobalQuery: req.GlobalQuery,
		},
		Results: make(map[string]Result),
	}

	// Iterate (Sequential for reliability/simplicity, can be parallelized later)
	for _, resQuery := range req.Resources {
		res, err := s.singleSearch(ctx, resQuery, req.GlobalQuery, req.Scope)
		if err != nil {
			// For now, return empty result for failed resource to avoid breaking entire page
			fmt.Printf("Error searching %s: %v\n", resQuery.Name, err)
			response.Results[resQuery.Name] = Result{
				Facets: make(map[string][]Facet),
				Data:   []interface{}{},
			}
			continue
		}
		response.Results[resQuery.Name] = res
	}

	return response, nil
}

func convertToInterfaceSlice(maps []map[string]interface{}) []interface{} {
	interfaces := make([]interface{}, len(maps))
	for i, v := range maps {
		interfaces[i] = v
	}
	return interfaces
}
