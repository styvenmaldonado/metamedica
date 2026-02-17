output "dynamodb_table_arn" {
  description = "ARN of the DynamoDB users table"
  value       = aws_dynamodb_table.auth_data.arn
}

output "outbox_table_name" {
  description = "The name of the DynamoDB table for outbox events"
  value       = aws_dynamodb_table.auth_data.name
}

output "event_bus_name" {
  description = "Name of the main EventBridge event bus"
  value       = aws_cloudwatch_event_bus.main.name
}
