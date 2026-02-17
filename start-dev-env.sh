#!/bin/bash
set -e

# start-dev-env.sh

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}Starting Metamedica Development Environment...${NC}"

# 1. Start LocalStack
echo -e "${GREEN}1. Launching LocalStack...${NC}"
    echo "Stopping existing LocalStack if running..."
    docker rm -f localstack_main 2>/dev/null || true

    # Startup LocalStack with specific ports as requested
    docker run -d --rm --name localstack_main \
      -p 4566:4566 -p 4510-4559:4510-4559 \
      -e SERVICES=dynamodb,events,sqs,s3,iam,sts,ses \
      -e DOCKER_HOST=unix:///var/run/docker.sock \
      localstack/localstack
    
    echo "Waiting for LocalStack to be ready..."
    # Wait until generic health check passes
    until curl -s http://localhost:4566/_localstack/health | grep "\"available\"" > /dev/null; do
        printf "."
        sleep 2
    done
    echo " LocalStack is ready!"

# 2. Provision Infrastructure (Terraform)
echo -e "${GREEN}2. Provisioning Infrastructure with Terraform...${NC}"
(
    cd metamedica-auth-go/terraform
    
    # Check if .terraform directory exists, if not init
    if [ ! -d ".terraform" ]; then
        echo "Initializing Terraform..."
        terraform init
    fi

    echo "Applying Terraform configuration..."
    terraform apply -auto-approve
)

# 3. Start Service Dependencies (Docker Compose)
echo -e "${GREEN}3. Starting Service Dependencies...${NC}"

echo "Starting metamedica-auth-go dependencies (Valkey)..."
(cd metamedica-auth-go && docker-compose down -v && docker-compose up -d)

echo "Starting metamedica-notifications dependencies (DynamoDB Local)..."
(cd metamedica-notifications && docker-compose down -v && docker-compose up -d)

echo "Starting metamedica-auth-typesense dependencies (Typesense)..."
    # Force remove named volume manually if docker-compose down -v fails (e.g. "Resource in use")
    docker volume rm -f metamedica-auth-typesense_typesense_data 2>/dev/null || true
    (cd metamedica-auth-typesense && docker-compose down -v && docker-compose up -d)

    # Wait for Typesense to be ready
    echo "Waiting for Typesense to be ready..."
    until curl -s http://localhost:8108/health | grep "\"ok\":true" > /dev/null; do
        printf "."
        sleep 2
    done
    echo " Typesense is ready!"

    echo "Cleaning existing Typesense collections..."
    # Get all collection names using python3 for json parsing (jq replacement)
    COLLECTIONS=$(curl -s -H "X-TYPESENSE-API-KEY: xyz" http://localhost:8108/collections | python3 -c "import sys, json; print(' '.join([c['name'] for c in json.load(sys.stdin)]))")
    
    if [ -n "$COLLECTIONS" ]; then
        for COLLECTION in $COLLECTIONS; do
            echo "Deleting collection: $COLLECTION"
            curl -s -X DELETE -H "X-TYPESENSE-API-KEY: xyz" http://localhost:8108/collections/$COLLECTION > /dev/null
        done
        echo "All Typesense collections deleted."
    else
        echo "No collections found to delete."
    fi

echo -e "${BLUE}Environment Setup Complete!${NC}"
echo "------------------------------------------------"
echo -e "${GREEN}Services Running:${NC}"
echo "- LocalStack (AWS Mock):     :4566"
echo "- Valkey (Redis):            :6379"
echo "- DynamoDB Local:            :8000"
echo "- Typesense:                 :8108"
echo ""
echo -e "${BLUE}Next Steps - Run Go Simulators in separate terminals:${NC}"
echo "1. System Sender:  cd metamedica-notifications-system-sender && go run cmd/simulator/main.go"
echo "2. Notifications:  cd metamedica-notifications && go run cmd/simulator/main.go"
echo "3. Typesense:      cd metamedica-auth-typesense && go run cmd/simulator/main.go"
echo "4. Authorization:  cd metamedica-auth-go && go run cmd/main.go"
echo "------------------------------------------------"
