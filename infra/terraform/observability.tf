resource "azurerm_log_analytics_workspace" "cove" {
  name                = "${var.name_prefix}-logs"
  location            = azurerm_resource_group.cove.location
  resource_group_name = azurerm_resource_group.cove.name
  sku                 = "PerGB2018"
  retention_in_days   = 30
  daily_quota_gb      = 1
  tags                = var.tags
}
