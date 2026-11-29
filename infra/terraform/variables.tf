variable "location" {
  description = "Azure region for all resources."
  type        = string
  default     = "centralindia"
}

variable "resource_group_name" {
  description = "Resource group to create for the Cove test deployment."
  type        = string
  default     = "cove-dev-rg"
}

variable "name_prefix" {
  description = "Lowercase prefix used for Azure resource names."
  type        = string
  default     = "cove-dev"

  validation {
    condition     = can(regex("^[a-z0-9-]+$", var.name_prefix))
    error_message = "name_prefix must contain only lowercase letters, numbers, and hyphens."
  }
}

variable "cove_environment" {
  description = "Value for COVE_PRIMARY__ENV and COVE_OBSERVABILITY__ENVIRONMENT."
  type        = string
  default     = "staging"
}

variable "image" {
  description = "Container image for the Cove application."
  type        = string
  default     = "ghcr.io/akshay2642005/cove:latest"
}

variable "cpu" {
  description = "Container CPU allocation."
  type        = number
  default     = 0.25
}

variable "memory" {
  description = "Container memory allocation."
  type        = string
  default     = "0.5Gi"
}

variable "min_replicas" {
  description = "Minimum Container App replicas. Use 0 to scale to zero for cost savings."
  type        = number
  default     = 0
}

variable "max_replicas" {
  description = "Maximum Container App replicas."
  type        = number
  default     = 1
}

variable "database_host" {
  description = "External PostgreSQL hostname. Defaults to the Neon pooler host."
  type        = string
  default     = "ep-calm-cake-biuqos37-pooler.c-5.ap-southeast-1.aws.neon.tech"
}

variable "database_port" {
  description = "External PostgreSQL port."
  type        = number
  default     = 5432
}

variable "database_user" {
  description = "External PostgreSQL user."
  type        = string
  default     = "neondb_owner"
}

variable "database_name" {
  description = "External PostgreSQL database name."
  type        = string
  default     = "neondb"
}

variable "database_password" {
  description = "External PostgreSQL password."
  type        = string
  sensitive   = true
}

variable "database_sslmode" {
  description = "External PostgreSQL SSL mode."
  type        = string
  default     = "require"
}

variable "redis_host" {
  description = "External Redis hostname. Azure Managed Redis is not used."
  type        = string
}

variable "redis_port" {
  description = "External Redis port."
  type        = number
  default     = 6379
}

variable "redis_username" {
  description = "External Redis ACL username, if the provider requires one."
  type        = string
  default     = "default"
}

variable "redis_password" {
  description = "External Redis password."
  type        = string
  sensitive   = true
}

variable "redis_tls_enabled" {
  description = "Use TLS for the external Redis connection."
  type        = bool
  default     = true
}

variable "redis_tls_skip_verify" {
  description = "Skip Redis TLS certificate verification. Only for providers with self-signed certificates."
  type        = bool
  default     = false
}

variable "redis_db" {
  description = "External Redis logical database index."
  type        = number
  default     = 0
}

variable "auth_secret_key" {
  description = "Cove auth secret key."
  type        = string
  sensitive   = true
}

variable "auth_encryption_key" {
  description = "Cove endpoint-secret encryption key."
  type        = string
  sensitive   = true
}

variable "resend_api_key" {
  description = "Resend API key. A placeholder is acceptable for non-email testing."
  type        = string
  sensitive   = true
}

variable "ghcr_username" {
  description = "GitHub username for the private GHCR image."
  type        = string
  default     = "akshay2642005"
}

variable "ghcr_password" {
  description = "GitHub token with read:packages access to the private GHCR image."
  type        = string
  sensitive   = true
}

variable "allowed_private_cidrs" {
  description = "Comma-separated development-only SSRF allowlist. Keep empty outside local testing."
  type        = string
  default     = ""
}

variable "budget_enabled" {
  description = "Create a monthly Azure consumption budget."
  type        = bool
  default     = true
}

variable "budget_amount" {
  description = "Monthly budget amount in USD."
  type        = number
  default     = 1
}

variable "budget_start_date" {
  description = "Budget period start in RFC3339 format."
  type        = string
  default     = "2026-11-01T00:00:00Z"
}

variable "budget_end_date" {
  description = "Budget period end in RFC3339 format."
  type        = string
  default     = "2027-11-01T00:00:00Z"
}

variable "budget_notification_emails" {
  description = "Optional email addresses for budget notifications. Owner role is always notified."
  type        = list(string)
  default     = []
}

variable "tags" {
  description = "Tags applied to all supported resources."
  type        = map(string)
  default = {
    project     = "cove"
    environment = "staging"
    managed_by  = "terraform"
  }
}
