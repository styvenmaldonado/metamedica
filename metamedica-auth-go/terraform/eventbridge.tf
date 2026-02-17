resource "aws_cloudwatch_event_bus" "main" {
  name = "${var.project_name}-${var.service_name}-${var.environment}-main"

  tags = {
    Name        = "${var.project_name}-${var.service_name}-${var.environment}-main"
    Environment = var.environment
    ManagedBy   = "terraform"
    Service     = var.service_name
  }
}
