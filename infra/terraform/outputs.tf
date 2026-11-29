output "app_url" {
  description = "Public HTTPS URL for the Cove Container App."
  value       = "https://${azurerm_container_app.cove.latest_revision_fqdn}"
}

output "fqdn" {
  description = "Container App fully qualified domain name."
  value       = azurerm_container_app.cove.latest_revision_fqdn
}

output "app_name" {
  description = "Container App name."
  value       = azurerm_container_app.cove.name
}

output "resource_group_name" {
  description = "Resource group containing the deployment."
  value       = azurerm_resource_group.cove.name
}

output "postgres_host" {
  description = "External PostgreSQL hostname."
  value       = var.database_host
}

output "redis_host" {
  description = "Azure Managed Redis hostname."
  value       = azurerm_managed_redis.cove.hostname
}

output "workspace_id" {
  description = "Log Analytics workspace resource ID."
  value       = azurerm_log_analytics_workspace.cove.id
}
