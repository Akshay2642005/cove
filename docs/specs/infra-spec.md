# Infrastructure Spec: Cove Azure Development Deployment

Status: Proposed
Date: 2026-11-28

## Summary

Deploy Cove on Azure Container Apps in Central India as a reusable, declarative Pulumi project for testing, staging, and development dogfood. The deployment uses the existing GHCR image and a reusable Pulumi component under `infra/pulumi`. It keeps cost low by using Consumption pricing, scale-to-zero, small database and Redis tiers, and a Log Analytics daily cap.

This is not a production deployment. It does not include production hardening, high availability, private networking, or multi-region support.

## Context

Cove is a self-hosted webhook delivery platform. The repository already includes a root Dockerfile, but deployment will use the existing GHCR image. The application requires PostgreSQL, Redis, Clerk credentials, an encryption key, and a Resend API key.

The target Azure subscription is Azure for Students with about INR 9,000 credits. Cost must be strictly optimized. The target region is Central India.

Azure checks found only `NetworkWatcherRG` in Central India and no existing Container Apps. The exact GHCR image, tag, and visibility still need confirmation.

## Requirements

### Functional requirements

- Deploy Cove on Azure Container Apps.
- Use the existing GHCR image.
- Use Central India.
- Keep infrastructure declarative and reusable.
- Support scale to zero for cost optimization.
- Expose Cove over HTTPS.
- Provide PostgreSQL and Redis for Cove.
- Store Cove secrets safely.
- Configure Cove through environment variables.
- Provide stack outputs for the app URL, FQDN, resource group, app name, Postgres host, Redis host, and workspace ID.
- Support teardown and cost control.

### Non-functional requirements

- Optimize for student subscription credits.
- Avoid dedicated workload profiles.
- Avoid ACR, VNet, NAT gateway, Front Door, Application Gateway, private endpoints, zone redundancy, and high availability.
- Keep Log Analytics retention at 30 days with a daily cap.
- Keep Postgres and Redis at the smallest practical tiers.
- Allow the app to scale to zero.

### Cove configuration requirements

The deployment must set these Cove settings:

- `COVE_PRIMARY__ENV=staging`
- `COVE_SERVER__PORT=8080`
- `COVE_DATABASE__AUTO_MIGRATE=true` initially
- `COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS` empty
- `COVE_AUTH__SECRET_KEY` as a Pulumi secret
- `COVE_AUTH__ENCRYPTION_KEY` as a Pulumi secret
- `COVE_INTEGRATION__RESEND_API_KEY` as a Pulumi secret
- `COVE_DATABASE__PASSWORD` as a Pulumi secret
- `COVE_REDIS__PASSWORD` as a Pulumi secret

Other required database, Redis, server, observability, and rate-limit settings must be derived from the provisioned Azure resources.

## Architecture

### Resource model

The reusable component is `cove.NewPlatform`. It composes:

- `NewPostgres`: PostgreSQL Flexible Server, B1MS, 32 GB storage, 7-day backup
- `NewRedis`: Azure Cache for Redis, Basic C0
- `NewLogs`: Log Analytics workspace, 30-day retention, small daily cap
- `NewApp`: Container Apps environment and Container App
- Optional budget alert and tags

`NewApp` is reusable by itself for projects that already have PostgreSQL and Redis.

### Container App

- Image: existing GHCR image
- CPU: 0.25 vCPU
- Memory: 0.5 GiB
- Min replicas: 0
- Max replicas: 1
- Ingress: external HTTPS
- Target port: 8080

### Database

- Service: Azure Database for PostgreSQL Flexible Server
- Tier: Burstable B1MS
- Storage: 32 GB
- Backup: LRS, 7 days
- SSL enabled

### Redis

- Service: Azure Cache for Redis
- Tier: Basic C0
- TLS enabled

### Logging

- Service: Log Analytics
- Retention: 30 days
- Daily cap: small, for example 1 GB

## Cost guidance

Approximate monthly cost in USD:

- Scale to zero: about $38 to $40
- One warm replica: about $52 to $55
- Hybrid profile with external free Postgres and Redis: about $0 to $2

For a student subscription with about INR 9,000 credits, the hybrid profile is recommended unless all-Azure resources are needed. If using all-Azure resources, use scale to zero to minimize idle cost.

## Security and secrets

- Secrets are Pulumi secret inputs, not hardcoded.
- Required secrets:
  - `AuthSecretKey`
  - `AuthEncryptionKey`
  - `ResendAPIKey`
  - database password
  - Redis password
- `COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS` must remain empty in production and staging.
- Postgres uses SSL.
- Redis uses TLS.
- Postgres allows Azure services initially. This is acceptable for dogfood, but not final production security.

## Repository layout

```text
infra/pulumi/
  go.mod
  main.go
  Pulumi.yaml
  Pulumi.dev.yaml
  README.md
  cove/
    platform.go
    app.go
    postgres.go
    redis.go
    config.go
    outputs.go
```

Module path:

```text
github.com/Akshay2642005/cove/infra/pulumi
```

## Component design

### `cove.NewPlatform`

Composes the full stack:

1. Create PostgreSQL.
2. Create Redis.
3. Create Log Analytics.
4. Create Container Apps environment.
5. Create Container App.
6. Optionally create budget alert and tags.

### `cove.NewApp`

Creates only:

- Container Apps environment
- Container App

This is reusable for projects that already have PostgreSQL and Redis.

### Args

The component should accept:

- `Location`
- `Image`
- `CPU`
- `Memory`
- `MinReplicas`
- `MaxReplicas`
- database settings
- Redis settings
- secrets
- tags
- budget settings

### Outputs

The component should export:

- app URL
- FQDN
- resource group
- app name
- Postgres host
- Redis host
- workspace ID

## Execution plan

### Before implementation

1. User runs `pulumi login`.
2. Confirm `pulumi whoami`.
3. Confirm the exact GHCR image reference and visibility.
4. Confirm all-Azure versus hybrid profile.
5. Confirm minReplicas 0 or 1.
6. Confirm whether any existing Container App should be imported.

### Implementation

1. Scaffold a minimal Pulumi Go project under `infra/pulumi`.
2. Implement the `cove` component.
3. Wire `main.go` to Pulumi config and outputs.
4. Run `pulumi preview`.
5. Review resources and cost.
6. Run `pulumi up --yes` only after approval.
7. Verify `/healthz`, Container App revision, Postgres, and Redis with read-only commands.
8. Set `COVE_DATABASE__AUTO_MIGRATE=false` after first migration.
9. Add budget alert and tags.
10. Write `infra/pulumi/README.md`.
11. Provide a recap.

### Verification

After deployment, verify:

- Container App is running.
- `/healthz` returns healthy.
- Postgres is reachable.
- Redis is reachable.
- Application logs are available.
- Cost and resource tags are correct.

### Teardown

To remove all resources:

```text
pulumi destroy
```

Ensure all resources are deleted and no unexpected charges remain.

## Risks

- Azure for Students credits are limited.
- Scale-to-zero can pause outbox dispatch and retries while idle.
- Public Postgres and Redis endpoints are acceptable for dogfood but not production.
- The GHCR image must be public or Pulumi must receive registry credentials.
- Clock skew and service readiness can affect tests, but this deployment is non-production.

## Open decisions

- Whether Pulumi login has been completed by the user.
- Exact GHCR image and tag.
- Whether the image is public or private.
- All-Azure versus hybrid profile.
- minReplicas 0 versus 1.
- Whether any existing Container App should be imported.

## Non-goals

- Production hardening
- High availability
- Private networking
- ACR
- VNet
- NAT gateway
- Front Door
- Application Gateway
- Private endpoints
- Zone redundancy
- Multi-region support

## References

None.
