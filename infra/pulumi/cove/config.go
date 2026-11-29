package cove

import "github.com/pulumi/pulumi/sdk/v3/go/pulumi"

// DatabaseArgs describes the PostgreSQL server for a Cove deployment.
type DatabaseArgs struct {
	AdminLogin    string
	AdminPassword pulumi.StringInput
	Name          string
	Version       string
	StorageGB     int
}

// RedisArgs describes the Redis cache for a Cove deployment.
type RedisArgs struct {
	Capacity int
}

// SecretsArgs contains the secret values required by Cove.
type SecretsArgs struct {
	AuthSecretKey     pulumi.StringInput
	AuthEncryptionKey pulumi.StringInput
	ResendAPIKey      pulumi.StringInput
}

// RegistryArgs contains credentials for a private container registry.
type RegistryArgs struct {
	Username string
	Password pulumi.StringInput
}

// BudgetArgs describes an optional cost budget.
type BudgetArgs struct {
	Amount             float64
	Enabled            bool
	NotificationEmails []string
}

// LogAnalyticsArgs contains the values needed to connect a Container Apps
// environment to a Log Analytics workspace.
type LogAnalyticsArgs struct {
	CustomerID pulumi.StringInput
	SharedKey  pulumi.StringInput
}

// PlatformArgs describes a complete Cove deployment on Azure.
type PlatformArgs struct {
	Location    string
	Image       string
	CPU         float64
	Memory      string
	MinReplicas int
	MaxReplicas int

	Database DatabaseArgs
	Redis    RedisArgs
	Secrets  SecretsArgs
	Registry RegistryArgs
	Tags     map[string]string
	Budget   *BudgetArgs
}

// AppArgs describes a Cove Container Apps deployment. It is reusable for
// projects that already have PostgreSQL and Redis.
type AppArgs struct {
	Location          string
	Image             string
	CPU               float64
	Memory            string
	MinReplicas       int
	MaxReplicas       int
	ResourceGroupName pulumi.StringInput

	DatabaseHost     pulumi.StringInput
	DatabasePort     int
	DatabaseUser     string
	DatabasePassword pulumi.StringInput
	DatabaseName     string

	RedisAddress  pulumi.StringInput
	RedisPassword pulumi.StringInput

	Secrets  SecretsArgs
	Registry RegistryArgs
	Tags     map[string]string

	LogAnalytics *LogAnalyticsArgs
}
