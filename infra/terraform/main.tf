resource "random_id" "suffix" {
  byte_length = 3
}

locals {
  suffix             = random_id.suffix.hex
  redis_cluster_name = "${var.name_prefix}-redis-${local.suffix}"
}

resource "azurerm_resource_group" "cove" {
  name     = var.resource_group_name
  location = var.location
  tags     = var.tags
}
