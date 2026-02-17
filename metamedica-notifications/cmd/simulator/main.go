package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodbstreams"
	"github.com/gorilla/websocket"

	"metamedica-notifications/internal/handlers/archive"
	"metamedica-notifications/internal/handlers/count"
	"metamedica-notifications/internal/handlers/create"
	"metamedica-notifications/internal/handlers/distributor"
	"metamedica-notifications/internal/handlers/list"
	"metamedica-notifications/internal/handlers/read"
	"metamedica-notifications/internal/handlers/read_all"
	"metamedica-notifications/internal/handlers/stream"
	"metamedica-notifications/internal/handlers/ws_connect"
)

// Configurations
const (
	DynamoEndpoint        = "http://localhost:8000"
	SimulatorHTTPEndpoint = "http://localhost:3001" // Moved to 3001 to avoid conflict with SAM Local (3000)
	SimulatorWSEndpoint   = "http://localhost:8081" // For API Gateway Management calls
	Region                = "us-east-1"
	TableName             = "NotificationsTable"
	StreamDelay           = 500 * time.Millisecond
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Global map to store WS connections (in-memory for simulator)
var activeConnections = make(map[string]*websocket.Conn)

func main() {
	// Set Environment Variables for Handlers
	os.Setenv("AWS_REGION", Region)
	os.Setenv("TABLE_NAME", TableName)
	os.Setenv("EVENT_BUS_NAME", "Metamedica_Notifications")
	os.Setenv("DYNAMODB_ENDPOINT", DynamoEndpoint)
	os.Setenv("EVENTBRIDGE_ENDPOINT", SimulatorHTTPEndpoint) // Point EB to Simulator (PUT Events)
	os.Setenv("WEBSOCKET_API_ENDPOINT", SimulatorWSEndpoint) // Point API GW to Simulator (POST To Connection)

	// Set Dummy Credentials for AWS SDK
	os.Setenv("AWS_ACCESS_KEY_ID", "local")
	os.Setenv("AWS_SECRET_ACCESS_KEY", "local")

	// Configure X-Ray to avoid panics locally
	os.Setenv("AWS_XRAY_CONTEXT_MISSING", "LOG_ERROR")

	log.Println("Starting Metamedica Notification Simulator...")

	// 1. Ensure Table Exists
	ensureTable()

	// 2. Start WebSocket Server (:8081)
	go startWebSocketServer()

	// 3. Start Stream Poller (Background Worker)
	go startStreamPoller()

	// 4. Start HTTP Server (:3001) for Mock EventBridge/APIGW
	startHTTPServer()
}

func ensureTable() {
	sess := session.Must(session.NewSession(&aws.Config{
		Endpoint: aws.String(DynamoEndpoint),
		Region:   aws.String(Region),
	}))
	svc := dynamodb.New(sess)

	// Wait for DB to be ready
	for i := 0; i < 5; i++ {
		_, err := svc.ListTables(&dynamodb.ListTablesInput{})
		if err == nil {
			break
		}
		log.Println("Waiting for DynamoDB...", err)
		time.Sleep(2 * time.Second)
	}

	// Check if table exists
	_, err := svc.DescribeTable(&dynamodb.DescribeTableInput{TableName: aws.String(TableName)})
	if err == nil {
		log.Println("Table exists.")
		return
	}

	// Create Table
	log.Println("Creating table...")
	_, err = svc.CreateTable(&dynamodb.CreateTableInput{
		TableName: aws.String(TableName),
		AttributeDefinitions: []*dynamodb.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: aws.String("S")},
			{AttributeName: aws.String("SK"), AttributeType: aws.String("S")},
			{AttributeName: aws.String("GSI1_PK"), AttributeType: aws.String("S")},
			{AttributeName: aws.String("GSI1_SK"), AttributeType: aws.String("S")},
		},
		KeySchema: []*dynamodb.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: aws.String("HASH")},
			{AttributeName: aws.String("SK"), KeyType: aws.String("RANGE")},
		},
		GlobalSecondaryIndexes: []*dynamodb.GlobalSecondaryIndex{
			{
				IndexName: aws.String("GSI1"),
				KeySchema: []*dynamodb.KeySchemaElement{
					{AttributeName: aws.String("GSI1_PK"), KeyType: aws.String("HASH")},
					{AttributeName: aws.String("GSI1_SK"), KeyType: aws.String("RANGE")},
				},
				Projection: &dynamodb.Projection{ProjectionType: aws.String("ALL")},
				ProvisionedThroughput: &dynamodb.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
		},
		ProvisionedThroughput: &dynamodb.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5),
			WriteCapacityUnits: aws.Int64(5),
		},
		StreamSpecification: &dynamodb.StreamSpecification{
			StreamEnabled:  aws.Bool(true),
			StreamViewType: aws.String("NEW_AND_OLD_IMAGES"),
		},
	})
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	log.Println("Table created successfully.")
}

func startHTTPServer() {
	handler := func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Incoming HTTP Request: %s %s", r.Method, r.URL.Path)

		// Basic Routing Logic
		path := r.URL.Path
		method := r.Method

		// CORS Headers
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Amz-Date, X-Api-Key, X-Amz-Security-Token")

		// Handle Preflight OPTIONS
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Helper to create API Gateway Request
		createReq := func() events.APIGatewayProxyRequest {
			// Query Params
			queryParams := make(map[string]string)
			for k, v := range r.URL.Query() {
				if len(v) > 0 {
					queryParams[k] = v[0]
				}
			}

			// Path Params (Manual parsing for now)
			// expected /v1/notifications/{id}/read or /v1/notifications/{id}
			pathParams := make(map[string]string)
			// Simple logic: extract 'id' if path is longer than /v1/notifications/
			prefix := "/v1/notifications/"
			if len(path) > len(prefix) {
				subPath := path[len(prefix):]
				// Check for /read suffix
				if len(subPath) > 5 && subPath[len(subPath)-5:] == "/read" {
					pathParams["id"] = subPath[:len(subPath)-5]
				} else if subPath != "unread/count" && subPath != "read-all" {
					// Assume it is just {id} for Archive
					pathParams["id"] = subPath
				}
			}

			// Body
			var bodyStr string
			if r.Body != nil {
				var bodyMap map[string]interface{}
				if json.NewDecoder(r.Body).Decode(&bodyMap) == nil {
					bytes, _ := json.Marshal(bodyMap)
					bodyStr = string(bytes)
				}
			}

			// AUTHORIZATION LOGIC
			var authorizerCtx map[string]interface{}
			authEndpoint := os.Getenv("AUTHORIZER_ENDPOINT")

			// If Authorizer is configured, we MUST validate.
			if authEndpoint != "" {
				token := r.Header.Get("Authorization")
				if token == "" {
					token = r.URL.Query().Get("token")
				}

				// Call Authorizer
				authReq, _ := http.NewRequest("POST", authEndpoint, nil)
				q := authReq.URL.Query()
				if token != "" {
					q.Add("token", token)
				}
				authReq.URL.RawQuery = q.Encode()

				client := &http.Client{Timeout: 2 * time.Second}
				authResp, err := client.Do(authReq)
				if err != nil {
					log.Printf("HTTP Authorizer call failed: %v", err)
					// We can interpret this as 500 or 401
					// For safety, let's treat as denied for now or return error in context
				} else {
					defer authResp.Body.Close()
					if authResp.StatusCode == 200 {
						var authResult events.APIGatewayCustomAuthorizerResponse
						if json.NewDecoder(authResp.Body).Decode(&authResult) == nil {
							authorizerCtx = authResult.Context
							if authorizerCtx == nil {
								authorizerCtx = make(map[string]interface{})
							}
							// Inject principalId so auth.GetUserIDFromContext works
							if authResult.PrincipalID != "" {
								authorizerCtx["principalId"] = authResult.PrincipalID
							}
						}
					} else {
						log.Printf("HTTP Authorization failed. Status: %d", authResp.StatusCode)
						// Mark as unauthorized?
						// The handler might check authorizer context, or we can reject early.
						// Let's reject early if auth is required and failed.
						return events.APIGatewayProxyRequest{
							HTTPMethod: "DENY", // Signal to handler to drop
						}
					}
				}
			} else {
				// MOCK Default for dev if no authorizer
				authorizerCtx = map[string]interface{}{
					"principalId": "usr_123", // Default mock user (Fixed key)
				}
			}

			return events.APIGatewayProxyRequest{
				QueryStringParameters: queryParams,
				PathParameters:        pathParams,
				Body:                  bodyStr,
				Path:                  path,
				HTTPMethod:            method,
				RequestContext: events.APIGatewayProxyRequestContext{
					Authorizer: authorizerCtx,
				},
			}
		}

		var resp events.APIGatewayProxyResponse
		var err error
		req := createReq()

		// Check for Early Denial
		if req.HTTPMethod == "DENY" {
			http.Error(w, "Unauthorized", 401)
			return
		}

		// ROUTING
		if method == http.MethodGet && (path == "/v1/notifications" || path == "/v1/notifications/") {
			// LIST
			resp, err = list.Handler(context.Background(), req)

		} else if method == http.MethodGet && path == "/v1/notifications/unread/count" {
			// COUNT
			resp, err = count.Handler(context.Background(), req)

		} else if method == http.MethodPost && (path == "/v1/notifications" || path == "/v1/notifications/") {
			// CREATE
			resp, err = create.Handler(context.Background(), req)

		} else if method == http.MethodPut && len(req.PathParameters["id"]) > 0 {
			// MARK READ: /v1/notifications/{id}/read
			// Check if path ends with /read
			if len(path) > 5 && path[len(path)-5:] == "/read" {
				resp, err = read.Handler(context.Background(), req)
			} else {
				http.NotFound(w, r)
				return
			}

		} else if method == http.MethodPatch && path == "/v1/notifications/read-all" {
			// MARK ALL READ
			resp, err = read_all.Handler(context.Background(), req)

		} else if method == http.MethodDelete && len(req.PathParameters["id"]) > 0 {
			// ARCHIVE: /v1/notifications/{id}
			resp, err = archive.Handler(context.Background(), req)

		} else {
			http.NotFound(w, r)
			return
		}

		if err != nil {
			log.Printf("Handler Error: %v", err)
			http.Error(w, err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write([]byte(resp.Body))
	}

	// Register Handler for both paths to avoid Redirect 301 which loses CORS
	http.HandleFunc("/v1/notifications", handler)
	http.HandleFunc("/v1/notifications/", handler)

	// Mock EventBridge PutEvents (POST /)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		target := r.Header.Get("X-Amz-Target")
		log.Printf("Received Mock Request. Method: %s, Target: %s", r.Method, target)

		if target == "AWSEvents.PutEvents" {
			log.Println("Handling AWSEvents.PutEvents")
			var input map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				log.Printf("Failed to decode PutEvents body: %v", err)
				http.Error(w, "Bad Request", 400)
				return
			}

			entries, ok := input["Entries"].([]interface{})
			if !ok {
				log.Println("No Entries found in body")
				w.WriteHeader(200)
				return
			}

			log.Printf("Processing %d EventBridge entries", len(entries))

			for _, entry := range entries {
				e, ok := entry.(map[string]interface{})
				if !ok {
					continue
				}

				detail, ok := e["Detail"].(string)
				if !ok {
					log.Println("Detail is not a string")
					continue
				}

				log.Printf("Dispatching Detail to Distributor: %s", detail)

				sqsEvent := events.SQSEvent{
					Records: []events.SQSMessage{
						{
							Body: detail,
						},
					},
				}

				go func() {
					log.Println("Invoking Distributor Handler...")
					err := distributor.Handler(context.Background(), sqsEvent)
					if err != nil {
						log.Printf("Distributor error: %v", err)
					} else {
						log.Println("Distributor finished successfully")
					}
				}()
			}
			w.WriteHeader(200)
			return
		}

		log.Printf("Mock 404 for Target: %s", target)
		http.NotFound(w, r)
	})

	log.Println("HTTP Server (API & Mock EB) listening on :3001")
	log.Fatal(http.ListenAndServe(":3001", nil))
}

func startWebSocketServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 1. Handle @connections (API Gateway Management API)
		if r.Method == http.MethodPost {
			path := r.URL.Path
			if len(path) > 13 && path[:13] == "/@connections" {
				connID := path[14:]
				conn, ok := activeConnections[connID]
				if !ok {
					http.Error(w, "Gone", 410)
					return
				}
				var data json.RawMessage
				json.NewDecoder(r.Body).Decode(&data)
				conn.WriteMessage(websocket.TextMessage, []byte(data))
				return
			}
		}

		// 2. Handle WebSocket Upgrade ($connect)
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("Upgrade error:", err)
			return
		}

		connID := fmt.Sprintf("conn-%d-local", time.Now().UnixNano())
		activeConnections[connID] = conn

		// 3. Authorization Logic
		var principalID string
		var authContext map[string]interface{}

		authEndpoint := os.Getenv("AUTHORIZER_ENDPOINT")
		if authEndpoint != "" {
			token := r.URL.Query().Get("token") // WebSockets usually use query params for auth
			if token == "" {
				token = r.Header.Get("Authorization")
			}

			// Call Authorizer
			req, _ := http.NewRequest("POST", authEndpoint, nil)
			q := req.URL.Query()
			q.Add("token", token)
			req.URL.RawQuery = q.Encode()

			client := &http.Client{Timeout: 2 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				log.Printf("Authorizer call failed: %v", err)
				conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "Authorizer Error"))
				conn.Close()
				delete(activeConnections, connID)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != 200 {
				log.Printf("Authorization failed. Status: %d", resp.StatusCode)
				conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "Unauthorized"))
				conn.Close()
				delete(activeConnections, connID)
				return
			}

			// Parse Authorizer Response (APIGatewayCustomAuthorizerResponse)
			var authResp events.APIGatewayCustomAuthorizerResponse
			if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
				log.Printf("Failed to decode authorizer response: %v", err)
				conn.Close()
				delete(activeConnections, connID)
				return
			}

			principalID = authResp.PrincipalID
			authContext = authResp.Context

			log.Printf("Authorized connection %s for user %s", connID, principalID)

		} else {
			// FALLBACK: Mock logic (userId param)
			principalID = r.URL.Query().Get("userId")
			if principalID == "" {
				principalID = "anonymous"
			}
			log.Printf("Mock Authorized connection %s for user %s", connID, principalID)
		}

		// 4. Prepare Authorizer Map
		authMap := map[string]interface{}{
			"principalId": principalID,
		}
		for k, v := range authContext {
			authMap[k] = v
		}

		// 5. Invoke Connect Handler
		req := events.APIGatewayWebsocketProxyRequest{
			RequestContext: events.APIGatewayWebsocketProxyRequestContext{
				ConnectionID: connID,
				RouteKey:     "$connect",
				Authorizer:   authMap,
			},
			QueryStringParameters: map[string]string{
				"userId": principalID, // Legacy/Mock support
				"token":  r.URL.Query().Get("token"),
			},
		}

		resp, err := ws_connect.Handler(context.Background(), req)
		if err != nil || resp.StatusCode != 200 {
			log.Printf("Connect handler failed: %v %v", err, resp)
			conn.Close()
			delete(activeConnections, connID)
			return
		}

		// 5. Start Reader Loop
		go func() {
			defer func() {
				conn.Close()
				delete(activeConnections, connID)

				// Handle Disconnect
				dtReq := events.APIGatewayWebsocketProxyRequest{
					RequestContext: events.APIGatewayWebsocketProxyRequestContext{
						ConnectionID: connID,
						RouteKey:     "$disconnect",
					},
				}
				ws_connect.Handler(context.Background(), dtReq)
			}()

			for {
				_, _, err := conn.ReadMessage()
				if err != nil {
					break
				}
			}
		}()
	})

	log.Println("WebSocket Server listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}

func startStreamPoller() {
	sess := session.Must(session.NewSession(&aws.Config{
		Endpoint: aws.String(DynamoEndpoint),
		Region:   aws.String(Region),
	}))
	svc := dynamodb.New(sess)
	streamsSvc := dynamodbstreams.New(sess)

	// Find the StreamArn
	var streamArn *string
	for {
		desc, err := svc.DescribeTable(&dynamodb.DescribeTableInput{TableName: aws.String(TableName)})
		if err == nil && desc.Table.LatestStreamArn != nil {
			streamArn = desc.Table.LatestStreamArn
			break
		}
		time.Sleep(1 * time.Second)
	}
	log.Printf("Found Stream ARN: %s", *streamArn)

	for {
		descStream, err := streamsSvc.DescribeStream(&dynamodbstreams.DescribeStreamInput{
			StreamArn: streamArn,
		})
		if err != nil {
			log.Println("Error describing stream:", err)
			time.Sleep(StreamDelay)
			continue
		}

		shards := descStream.StreamDescription.Shards
		if len(shards) == 0 {
			time.Sleep(StreamDelay)
			continue
		}
		shard := shards[len(shards)-1]

		iterInput := &dynamodbstreams.GetShardIteratorInput{
			StreamArn:         streamArn,
			ShardId:           shard.ShardId,
			ShardIteratorType: aws.String("LATEST"),
		}

		iterOutput, err := streamsSvc.GetShardIterator(iterInput)
		if err != nil {
			log.Println("Error getting shard iterator:", err)
			time.Sleep(StreamDelay)
			continue
		}
		iterator := iterOutput.ShardIterator

		for iterator != nil {
			recs, err := streamsSvc.GetRecords(&dynamodbstreams.GetRecordsInput{
				ShardIterator: iterator,
			})
			if err != nil {
				log.Println("Error getting records:", err)
				iterator = nil
				break
			}

			if len(recs.Records) > 0 {
				log.Printf("Received %d records from stream", len(recs.Records))

				var lambdaRecords []events.DynamoDBEventRecord
				for _, r := range recs.Records {
					lambdaRec := events.DynamoDBEventRecord{
						AWSRegion:    aws.StringValue(r.AwsRegion),
						EventID:      aws.StringValue(r.EventID),
						EventName:    aws.StringValue(r.EventName),
						EventSource:  aws.StringValue(r.EventSource),
						EventVersion: aws.StringValue(r.EventVersion),
						Change: events.DynamoDBStreamRecord{
							ApproximateCreationDateTime: events.SecondsEpochTime{Time: *r.Dynamodb.ApproximateCreationDateTime},
							Keys:                        convertMap(r.Dynamodb.Keys),
							NewImage:                    convertMap(r.Dynamodb.NewImage),
							OldImage:                    convertMap(r.Dynamodb.OldImage),
							SequenceNumber:              aws.StringValue(r.Dynamodb.SequenceNumber),
							SizeBytes:                   aws.Int64Value(r.Dynamodb.SizeBytes),
							StreamViewType:              aws.StringValue(r.Dynamodb.StreamViewType),
						},
					}
					lambdaRecords = append(lambdaRecords, lambdaRec)
				}

				event := events.DynamoDBEvent{
					Records: lambdaRecords,
				}

				_, err := stream.Handler(context.Background(), event)
				if err != nil {
					log.Printf("Stream Handler error: %v", err)
				}
			}

			iterator = recs.NextShardIterator
			time.Sleep(time.Second)
		}

		time.Sleep(StreamDelay)
	}
}

func convertMap(input map[string]*dynamodb.AttributeValue) map[string]events.DynamoDBAttributeValue {
	if input == nil {
		return nil
	}
	output := make(map[string]events.DynamoDBAttributeValue)
	for k, v := range input {
		output[k] = convertAttr(v)
	}
	return output
}

func convertAttr(v *dynamodb.AttributeValue) events.DynamoDBAttributeValue {
	if v.S != nil {
		return events.NewStringAttribute(*v.S)
	} else if v.N != nil {
		return events.NewNumberAttribute(*v.N)
	} else if v.BOOL != nil {
		return events.NewBooleanAttribute(*v.BOOL)
	} else if v.NULL != nil && *v.NULL {
		return events.NewNullAttribute()
	} else if v.M != nil {
		return events.NewMapAttribute(convertMap(v.M))
	} else if v.L != nil {
		list := []events.DynamoDBAttributeValue{}
		for _, item := range v.L {
			list = append(list, convertAttr(item))
		}
		return events.NewListAttribute(list)
	}
	return events.NewNullAttribute() // Default or Fallback
}
