resource "azurerm_managed_redis" "cove" {
  name                  = local.redis_cluster_name
  resource_group_name   = azurerm_resource_group.cove.name
  location              = azurerm_resource_group.cove.location
  sku_name              = var.redis_sku_name
  public_network_access = "Enabled"
  tags                  = var.tags

  default_database {
    client_protocol                    = "Encrypted"
    access_keys_authentication_enabled = true
  }
}
