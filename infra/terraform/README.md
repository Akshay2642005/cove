# Cove Terraform deployment

This is the Terraform equivalent of `infra/pulumi`. It deploys Cove to Azure
Container Apps in Central India for testing, staging, and dogfood use. The
application uses an external Neon PostgreSQL database and an external Redis
instance. Azure Managed Redis is not used: it defaults to an OSS-clustered
database, and both the cache client and Asynq are single-node clients that
cannot follow hash-slot `MOVED` redirects.

## Resources

- Resource group
- Log Analytics workspace with a 1 GB daily cap
- Container Apps environment
- Container App using the private GHCR image
- Optional monthly consumption budget
- External Neon PostgreSQL database configured through Terraform variables
- External Redis configured through Terraform variables

## Prerequisites

- Terraform 1.6 or newer
- Azure CLI logged in to the target subscription
- A GHCR token with `read:packages` access
- The Cove image already pushed to GHCR
- A Neon PostgreSQL database and its connection details

## Database migrations

The Container App runs with `COVE_DATABASE__AUTO_MIGRATE=true`. To migrate
manually, run from the repository root:

```sh
tern migrate -m ./internal/database/migrations --conn-string "postgresql://USER:PASSWORD@HOST/neondb?sslmode=require"
```

## Usage

```sh
cd infra/terraform
cp terraform.tfvars.example terraform.tfvars
# Fill in terraform.tfvars with real values.
terraform init
terraform fmt -check
terraform validate
terraform plan
terraform apply
```

Show outputs:

```sh
terraform output
```

Destroy the test deployment:

```sh
terraform destroy
```

## Secrets

`terraform.tfvars` is gitignored. Do not commit it.

Required secret values:

- `database_password`
- `auth_secret_key`
- `auth_encryption_key`
- `resend_api_key`
- `ghcr_password`
- `redis_password`

The Redis connection is supplied in tfvars (`redis_host`, `redis_port`,
`redis_username`, `redis_password`, `redis_tls_enabled`, `redis_db`) and injected
into the Container App as a secret. The Redis instance must allow single-node
(non-cluster) clients. Any provider that speaks plain Redis works, for example
Upstash, Redis Cloud, or a self-hosted instance.

Terraform state contains sensitive values. For anything beyond a local test,
use an encrypted remote backend such as Azure Storage.

## Cost and behaviour notes

- `min_replicas = 0` allows the Container App to scale to zero, but delivery
  processing pauses while no replica is running.
- Set `min_replicas = 1` for reliable delivery processing.
- The budget defaults to 1 USD per month to catch unexpected spend.
- `allowed_private_cidrs` must stay empty outside local testing. It is a
  development-only SSRF allowlist.
- The Resend key can be a placeholder if welcome-email testing is not needed.
- PostgreSQL is external. Keep its connection details consistent with the
  Neon database that was migrated.
