package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/metamedica/metamedica-auth-typesense/internal/search"
)

var svc *search.Service

func init() {
	host := os.Getenv("TYPESENSE_HOST")
	apiKey := os.Getenv("TYPESENSE_API_KEY")
	if host == "" || apiKey == "" {
		log.Fatal("TYPESENSE_HOST and TYPESENSE_API_KEY must be set")
	}
	svc = search.NewService(host, apiKey)
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	queryP := request.QueryStringParameters
	q := queryP["q"]
	if q == "" {
		q = "*"
	}

	opts := search.SearchOptions{
		FilterBy: queryP["filter_by"],
		SortBy:   queryP["sort_by"],
	}

	if val, ok := queryP["page"]; ok {
		opts.Page, _ = strconv.Atoi(val)
	}
	if val, ok := queryP["per_page"]; ok {
		opts.PerPage, _ = strconv.Atoi(val)
	}
	if val, ok := queryP["offset"]; ok {
		opts.Offset, _ = strconv.Atoi(val)
	}
	if val, ok := queryP["limit"]; ok {
		opts.Limit, _ = strconv.Atoi(val)
	}

	// Routing based on resource path

	// Strict Single Endpoint Architecture
	if request.Resource != "/search" {
		log.Printf("Unknown or deprecated path: %s", request.Resource)
		return events.APIGatewayProxyResponse{
			StatusCode: 404,
			Body:       `{"error": "Not Found. Use POST /search"}`,
		}, nil
	}

	if request.HTTPMethod != "POST" {
		return events.APIGatewayProxyResponse{StatusCode: 405, Body: `{"error": "Method Not Allowed"}`}, nil
	}

	var req search.UnifiedSearchRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 400, Body: `{"error": "Invalid JSON"}`}, nil
	}

	uResults, err := svc.UnifiedSearch(ctx, req)
	if err != nil {
		log.Printf("Error searching: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       `{"error": "Internal Server Error"}`,
		}, nil
	}

	body, err := json.Marshal(uResults)
	if err != nil {
		log.Printf("Error marshalling results: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       `{"error": "Internal Server Error"}`,
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(body),
	}, nil
}

func main() {
	lambda.Start(handler)
}
