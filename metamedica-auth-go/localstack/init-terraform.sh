#!/bin/bash
echo "Initializing Terraform and applying configurations..."

# Navigate to the Terraform directory within the container
cd /terraform

# Initialize Terraform
terraform init

# Apply Terraform configurations
terraform apply -auto-approve

echo "Terraform configurations applied."

# Optional: Output some Terraform outputs if needed for debugging or other scripts
# terraform output -json > /tmp/terraform-outputs.json
