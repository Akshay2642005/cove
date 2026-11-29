resource "azurerm_consumption_budget_resource_group" "cove" {
  count = var.budget_enabled ? 1 : 0

  name              = "${var.name_prefix}-budget"
  resource_group_id = azurerm_resource_group.cove.id
  amount            = var.budget_amount
  time_grain        = "Monthly"

  time_period {
    start_date = var.budget_start_date
    end_date   = var.budget_end_date
  }

  notification {
    enabled        = true
    operator       = "GreaterThanOrEqualTo"
    threshold      = 80
    threshold_type = "Actual"
    contact_roles  = ["Owner"]
    contact_emails = var.budget_notification_emails
  }

  notification {
    enabled        = true
    operator       = "GreaterThanOrEqualTo"
    threshold      = 100
    threshold_type = "Actual"
    contact_roles  = ["Owner"]
    contact_emails = var.budget_notification_emails
  }
}
