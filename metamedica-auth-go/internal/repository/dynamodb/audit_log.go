package dynamodb

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
)

type dynamoDBAuditLogRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewAuditLogRepository(client *dynamodb.Client, tableName string) repository.AuditLogRepository {
	return &dynamoDBAuditLogRepository{
		client:    client,
		tableName: tableName,
	}
}

func (r *dynamoDBAuditLogRepository) Save(ctx context.Context, log *model.AuditLog) error {
	item, err := attributevalue.MarshalMap(log)
	if err != nil {
		return fmt.Errorf("failed to marshal audit log: %w", err)
	}

	// Add keys for DynamoDB single-table design
	pk := fmt.Sprintf("AUDIT#%s", log.ID)
	sk := fmt.Sprintf("AUDIT#%s", log.ID)
	gsi1Pk := fmt.Sprintf("TENANT#%s", log.TenantID)
	gsi1Sk := fmt.Sprintf("TS#%s", log.Timestamp.Format(time.RFC3339Nano))

	item["PK"] = &types.AttributeValueMemberS{Value: pk}
	item["SK"] = &types.AttributeValueMemberS{Value: sk}
	item["DocType"] = &types.AttributeValueMemberS{Value: "audit_log"}
	item["GSI1_PK"] = &types.AttributeValueMemberS{Value: gsi1Pk}
	item["GSI1_SK"] = &types.AttributeValueMemberS{Value: gsi1Sk}

	input := &dynamodb.PutItemInput{
		Item:      item,
		TableName: &r.tableName,
	}

	_, err = r.client.PutItem(ctx, input)
	return err
}

func (r *dynamoDBAuditLogRepository) Find(ctx context.Context, filters repository.FindAuditLogsFilters) ([]*model.AuditLog, error) {
	keyCondBuilder := expression.Key("GSI1_PK").Equal(expression.Value(fmt.Sprintf("TENANT#%s", filters.TenantID)))

	if !filters.StartDate.IsZero() && !filters.EndDate.IsZero() {
		startSK := fmt.Sprintf("TS#%s", filters.StartDate.Format(time.RFC3339Nano))
		endSK := fmt.Sprintf("TS#%s", filters.EndDate.Format(time.RFC3339Nano))
		keyCondBuilder = keyCondBuilder.And(expression.Key("GSI1_SK").Between(expression.Value(startSK), expression.Value(endSK)))
	} else if !filters.StartDate.IsZero() {
		startSK := fmt.Sprintf("TS#%s", filters.StartDate.Format(time.RFC3339Nano))
		keyCondBuilder = keyCondBuilder.And(expression.Key("GSI1_SK").GreaterThanEqual(expression.Value(startSK)))
	} else if !filters.EndDate.IsZero() {
		endSK := fmt.Sprintf("TS#%s", filters.EndDate.Format(time.RFC3339Nano))
		keyCondBuilder = keyCondBuilder.And(expression.Key("GSI1_SK").LessThanEqual(expression.Value(endSK)))
	}

	exprBuilder := expression.NewBuilder().WithKeyCondition(keyCondBuilder)

	// Build filter expression for non-key attributes
	var filterBuilder *expression.ConditionBuilder
	if filters.UserID != "" {
		fb := expression.Name("ActorID").Equal(expression.Value(filters.UserID))
		filterBuilder = &fb
	}
	if filters.Action != "" {
		actionFilter := expression.Name("Action").Equal(expression.Value(filters.Action))
		if filterBuilder == nil {
			filterBuilder = &actionFilter
		} else {
			fb := filterBuilder.And(actionFilter)
			filterBuilder = &fb
		}
	}

	if filters.TargetID != "" {
		targetFilter := expression.Name("TargetID").Equal(expression.Value(filters.TargetID))
		if filterBuilder == nil {
			filterBuilder = &targetFilter
		} else {
			fb := filterBuilder.And(targetFilter)
			filterBuilder = &fb
		}
	}

	if filterBuilder != nil {
		exprBuilder = exprBuilder.WithFilter(*filterBuilder)
	}

	expr, err := exprBuilder.Build()
	if err != nil {
		return nil, fmt.Errorf("failed to build dynamodb query expression: %w", err)
	}

	queryInput := &dynamodb.QueryInput{
		TableName:                 &r.tableName,
		IndexName:                 aws.String("GSI1"),
		KeyConditionExpression:    expr.KeyCondition(),
		FilterExpression:          expr.Filter(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
		ScanIndexForward:          aws.Bool(false), // Most recent first
	}

	paginator := dynamodb.NewQueryPaginator(r.client, queryInput, func(o *dynamodb.QueryPaginatorOptions) {
		o.Limit = int32(filters.PageSize)
	})

	var logs []*model.AuditLog
	pageNum := 0
	for paginator.HasMorePages() && pageNum < filters.Page {
		pageNum++
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get page %d from dynamodb: %w", pageNum, err)
		}
		if pageNum == filters.Page {
			if err := attributevalue.UnmarshalListOfMaps(page.Items, &logs); err != nil {
				return nil, fmt.Errorf("failed to unmarshal audit logs: %w", err)
			}
			break
		}
	}

	return logs, nil
}
