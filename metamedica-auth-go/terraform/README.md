# Terraform Infrastructure for LocalStack

This directory contains Terraform configuration to provision AWS infrastructure in LocalStack for local development.

## Resources Created

- **DynamoDB Table**: `users`
  - Primary Key: `id` (String)

- **DynamoDB Table**: `outbox`
  - Purpose: Implements the Transactional Outbox pattern for reliable event publishing.
  - Primary Key: `id` (String)
  - Global Secondary Index: `StatusIndex`
    - Hash Key: `status`

- **SQS Queue**: `auth-events`
  - Used for publishing authentication events

## Prerequisites

- Docker and Docker Compose running
- LocalStack container running on port 4566
- Terraform >= 1.0 installed

## Usage

### Initialize Terraform

```bash
cd terraform
terraform init
```

### Plan Infrastructure

```bash
terraform plan
```

### Apply Infrastructure

```bash
terraform apply
```

### Destroy Infrastructure

```bash
terraform destroy
```

## Integration with Docker Compose

The infrastructure is automatically provisioned when LocalStack starts via the init script in `localstack/init-terraform.sh`.

## Environment Variables

The Terraform configuration uses the following LocalStack endpoints:
- DynamoDB: `http://localhost:4566`
- SQS: `http://localhost:4566`
- S3: `http://localhost:4566`
- IAM: `http://localhost:4566`
- STS: `http://localhost:4566`

## Notes

- This configuration is for **local development only**
- For production, use proper AWS credentials and remove LocalStack-specific settings
- The `test` credentials are hardcoded for LocalStack compatibility
