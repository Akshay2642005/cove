resource "azurerm_resource_group" "cove" {
  name     = var.resource_group_name
  location = var.location
  tags     = var.tags
}
