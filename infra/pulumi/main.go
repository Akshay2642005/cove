package main

import (
	"github.com/Akshay2642005/cove/infra/pulumi/cove"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		cfg := config.New(ctx, "")

		location := cfg.Get("location")
		if location == "" {
			location = "centralindia"
		}

		image := cfg.Get("image")
		if image == "" {
			image = "ghcr.io/akshay2642005/cove:latest"
		}

		cpu := cfg.GetFloat64("cpu")
		if cpu == 0 {
			cpu = 0.25
		}

		memory := cfg.Get("memory")
		if memory == "" {
			memory = "0.5Gi"
		}

		minReplicas := cfg.GetInt("minReplicas")
		maxReplicas := cfg.GetInt("maxReplicas")
		if maxReplicas == 0 {
			maxReplicas = 1
		}

		databaseAdminLogin := cfg.Get("databaseAdminLogin")
		if databaseAdminLogin == "" {
			databaseAdminLogin = "coveadmin"
		}

		databaseAdminPassword := cfg.RequireSecret("databaseAdminPassword")
		databaseName := cfg.Get("databaseName")
		if databaseName == "" {
			databaseName = "cove"
		}

		authSecretKey := cfg.RequireSecret("authSecretKey")
		authEncryptionKey := cfg.RequireSecret("authEncryptionKey")
		resendAPIKey := cfg.RequireSecret("resendApiKey")
		registryUsername := cfg.Require("registryUsername")
		registryPassword := cfg.RequireSecret("registryPassword")

		budgetAmount := cfg.GetFloat64("budgetAmount")
		if budgetAmount == 0 {
			budgetAmount = 1
		}

		budgetEnabled := true
		if value, err := cfg.TryBool("budgetEnabled"); err == nil {
			budgetEnabled = value
		}

		var tags map[string]string
		if err := cfg.GetObject("tags", &tags); err != nil {
			tags = map[string]string{}
		}

		outputs, err := cove.NewPlatform(ctx, "cove", &cove.PlatformArgs{
			Location:    location,
			Image:       image,
			CPU:         cpu,
			Memory:      memory,
			MinReplicas: minReplicas,
			MaxReplicas: maxReplicas,
			Database: cove.DatabaseArgs{
				AdminLogin:    databaseAdminLogin,
				AdminPassword: databaseAdminPassword,
				Name:          databaseName,
				Version:       "16",
				StorageGB:     32,
			},
			Redis: cove.RedisArgs{
				Capacity: 0,
			},
			Secrets: cove.SecretsArgs{
				AuthSecretKey:     authSecretKey,
				AuthEncryptionKey: authEncryptionKey,
				ResendAPIKey:      resendAPIKey,
			},
			Registry: cove.RegistryArgs{
				Username: registryUsername,
				Password: registryPassword,
			},
			Tags: tags,
			Budget: &cove.BudgetArgs{
				Amount:  budgetAmount,
				Enabled: budgetEnabled,
			},
		})
		if err != nil {
			return err
		}

		ctx.Export("appUrl", outputs.AppURL)
		ctx.Export("fqdn", outputs.FQDN)
		ctx.Export("resourceGroupName", outputs.ResourceGroupName)
		ctx.Export("appName", outputs.AppName)
		ctx.Export("postgresHost", outputs.PostgresHost)
		ctx.Export("redisHost", outputs.RedisHost)
		ctx.Export("workspaceId", outputs.WorkspaceID)

		return nil
	})
}
