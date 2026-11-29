# PostgreSQL is intentionally external for this deployment.
#
# The Azure for Students subscription cannot currently provision a PostgreSQL
# Flexible Server in centralindia, so Cove uses a Neon PostgreSQL database.
# Configure the connection through the database_* Terraform variables. The
# application creates and migrates its schema when COVE_DATABASE__AUTO_MIGRATE
# is true.

locals {
  external_postgres_host = var.database_host
}
