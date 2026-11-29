resource "azurerm_container_app_environment" "cove" {
  name                       = "${var.name_prefix}-env"
  location                   = azurerm_resource_group.cove.location
  resource_group_name        = azurerm_resource_group.cove.name
  log_analytics_workspace_id = azurerm_log_analytics_workspace.cove.id
  tags                       = var.tags
}

resource "azurerm_container_app" "cove" {
  name                         = var.name_prefix
  container_app_environment_id = azurerm_container_app_environment.cove.id
  resource_group_name          = azurerm_resource_group.cove.name
  revision_mode                = "Single"
  tags                         = var.tags

  secret {
    name  = "db-password"
    value = var.database_password
  }

  secret {
    name  = "redis-password"
    value = var.redis_password
  }

  secret {
    name  = "auth-secret-key"
    value = var.auth_secret_key
  }

  secret {
    name  = "auth-encryption-key"
    value = var.auth_encryption_key
  }

  secret {
    name  = "resend-api-key"
    value = var.resend_api_key
  }

  secret {
    name  = "registry-password"
    value = var.ghcr_password
  }

  registry {
    server               = "ghcr.io"
    username             = var.ghcr_username
    password_secret_name = "registry-password"
  }

  template {
    min_replicas = var.min_replicas
    max_replicas = var.max_replicas

    container {
      name   = "cove"
      image  = var.image
      cpu    = var.cpu
      memory = var.memory

      env {
        name  = "COVE_PRIMARY__ENV"
        value = var.cove_environment
      }

      env {
        name  = "COVE_SERVER__PORT"
        value = "8080"
      }

      env {
        name  = "COVE_SERVER__READ_TIMEOUT"
        value = "30"
      }

      env {
        name  = "COVE_SERVER__WRITE_TIMEOUT"
        value = "30"
      }

      env {
        name  = "COVE_SERVER__IDLE_TIMEOUT"
        value = "60"
      }

      env {
        name  = "COVE_SERVER__CORS_ALLOWED_ORIGINS"
        value = "*"
      }

      env {
        name  = "COVE_SERVER__SHUTDOWN_TIMEOUT"
        value = "30"
      }

      env {
        name  = "COVE_SERVER__DRAIN_TIMEOUT"
        value = "15"
      }

      env {
        name  = "COVE_SERVER__COMPRESSION"
        value = "true"
      }

      env {
        name  = "COVE_SERVER__REQUEST_TIMEOUT"
        value = "10"
      }

      env {
        name  = "COVE_SERVER__SECURITY_HSTS"
        value = "0"
      }

      env {
        name  = "COVE_SERVER__REQUEST_BODY_LOG"
        value = "false"
      }

      env {
        name  = "COVE_DATABASE__MAX_OPEN_CONNS"
        value = "25"
      }

      env {
        name  = "COVE_DATABASE__MAX_IDLE_CONNS"
        value = "25"
      }

      env {
        name  = "COVE_DATABASE__CONN_MAX_LIFETIME"
        value = "300"
      }

      env {
        name  = "COVE_DATABASE__CONN_MAX_IDLE_TIME"
        value = "300"
      }

      env {
        name  = "COVE_DATABASE__CONNECT_RETRIES"
        value = "3"
      }

      env {
        name  = "COVE_DATABASE__CONNECT_RETRY_DELAY"
        value = "2"
      }

      env {
        name  = "COVE_DATABASE__HOST"
        value = var.database_host
      }

      env {
        name  = "COVE_DATABASE__PORT"
        value = tostring(var.database_port)
      }

      env {
        name  = "COVE_DATABASE__USER"
        value = var.database_user
      }

      env {
        name        = "COVE_DATABASE__PASSWORD"
        secret_name = "db-password"
      }

      env {
        name  = "COVE_DATABASE__NAME"
        value = var.database_name
      }

      env {
        name  = "COVE_DATABASE__SSL_MODE"
        value = var.database_sslmode
      }

      env {
        name  = "COVE_DATABASE__AUTO_MIGRATE"
        value = "true"
      }

      env {
        name  = "COVE_REDIS__ADDRESS"
        value = "${var.redis_host}:${var.redis_port}"
      }

      env {
        name  = "COVE_REDIS__DB"
        value = tostring(var.redis_db)
      }

      env {
        name  = "COVE_REDIS__USERNAME"
        value = var.redis_username
      }

      env {
        name  = "COVE_REDIS__TLS_ENABLED"
        value = tostring(var.redis_tls_enabled)
      }

      env {
        name  = "COVE_REDIS__TLS_SKIP_VERIFY"
        value = tostring(var.redis_tls_skip_verify)
      }

      env {
        name        = "COVE_REDIS__PASSWORD"
        secret_name = "redis-password"
      }

      env {
        name        = "COVE_AUTH__SECRET_KEY"
        secret_name = "auth-secret-key"
      }

      env {
        name        = "COVE_AUTH__ENCRYPTION_KEY"
        secret_name = "auth-encryption-key"
      }

      env {
        name        = "COVE_INTEGRATION__RESEND_API_KEY"
        secret_name = "resend-api-key"
      }

      env {
        name  = "COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS"
        value = var.allowed_private_cidrs
      }

      env {
        name  = "COVE_OBSERVABILITY__SERVICE_NAME"
        value = "cove"
      }

      env {
        name  = "COVE_OBSERVABILITY__ENVIRONMENT"
        value = var.cove_environment
      }
    }
  }

  ingress {
    external_enabled           = true
    target_port                = 8080
    transport                  = "auto"
    allow_insecure_connections = false

    traffic_weight {
      percentage      = 100
      latest_revision = true
    }
  }
}
