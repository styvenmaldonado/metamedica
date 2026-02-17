resource "aws_dynamodb_table" "auth_data" {
  name           = "${var.project_name}-${var.service_name}-${var.environment}-data"
  billing_mode   = "PROVISIONED"
  read_capacity  = 5
  write_capacity = 5
  hash_key       = "PK"
  range_key      = "SK"

  attribute {
    name = "PK"
    type = "S"
  }
  attribute {
    name = "SK"
    type = "S"
  }
  attribute {
    name = "GSI1_PK"
    type = "S"
  }
  attribute {
    name = "GSI1_SK"
    type = "S"
  }
  attribute {
    name = "GSI2_PK"
    type = "S"
  }
  attribute {
    name = "GSI2_SK"
    type = "S"
  }
  attribute {
    name = "GSI3_PK"
    type = "S"
  }
  attribute {
    name = "GSI3_SK"
    type = "S"
  }
  # Add other attributes that might be projected or used in other GSIs
  # For example, LastLoginAt, though it might not need to be a top-level attribute definition
  # if only used in the main table or simple updates.

  # --- Tenant Access Patterns ---
  #
  # 1. Get Tenant by ID:
  #    - PK: TENANT#<tenant_id>
  #    - SK: TENANT#<tenant_id>
  #
  # 2. Get Tenant by Name (using GSI1):
  #    - GSI1_PK: TENANT#BY_NAME
  #    - GSI1_SK: <tenant_name>
  #
  # The Tenant object itself is stored as a DynamoDB item with attributes
  # corresponding to the fields in the Tenant struct.

  global_secondary_index {
    name            = "GSI1"
    hash_key        = "GSI1_PK"
    range_key       = "GSI1_SK"
    projection_type = "ALL" # Or KEYS_ONLY/INCLUDE for optimization
    read_capacity   = 5
    write_capacity  = 5
  }

  global_secondary_index {
    name            = "GSI2_Unpublished"
    hash_key        = "GSI2_PK"
    range_key       = "GSI2_SK"
    projection_type = "ALL"
    read_capacity   = 5
    write_capacity  = 5
  }

  global_secondary_index {
    name            = "GSI3"
    hash_key        = "GSI3_PK"
    range_key       = "GSI3_SK"
    projection_type = "ALL"
    read_capacity   = 5
    write_capacity  = 5
  }

  tags = {
    Name        = "${var.project_name}-${var.service_name}-${var.environment}-data"
    Environment = var.environment
    ManagedBy   = "terraform"
    Service     = var.service_name
  }
}