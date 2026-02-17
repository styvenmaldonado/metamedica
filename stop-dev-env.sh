#!/bin/bash

# stop-dev-env.sh

echo "Stopping Metamedica Development Environment..."

echo "Stopping LocalStack..."
docker stop localstack_main 2>/dev/null || echo "LocalStack not running"

echo "Stopping metamedica-auth-go services..."
(cd metamedica-auth-go && docker-compose down)
docker rm -f valkey 2>/dev/null || true

echo "Stopping metamedica-notifications services..."
(cd metamedica-notifications && docker-compose down)
docker rm -f dynamodb-local 2>/dev/null || true
docker rm -f dynamodb-admin 2>/dev/null || true

echo "Stopping metamedica-auth-typesense services..."
(cd metamedica-auth-typesense && docker-compose down)

echo "Environment stopped."
