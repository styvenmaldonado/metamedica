variable "service_name" {
  description = "The name of the service"
  type        = string
  default     = "metamedica-auth"
}

variable "environment" {
  description = "The environment name"
  type        = string
  default     = "dev"
}

variable "project_name" {
  description = "The name of the project"
  type        = string
  default     = "metamedica"
}
