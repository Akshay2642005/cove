package cove

import (
	"fmt"

	"github.com/pulumi/pulumi-azure-native-sdk/dbforpostgresql/v3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func newPostgres(ctx *pulumi.Context, name, resourceGroupName, location string, database DatabaseArgs, tags map[string]string) (*dbforpostgresql.Server, error) {
	adminLogin := database.AdminLogin
	if adminLogin == "" {
		adminLogin = "coveadmin"
	}
	version := database.Version
	if version == "" {
		version = "16"
	}
	storageGB := database.StorageGB
	if storageGB <= 0 {
		storageGB = 32
	}

	server, err := dbforpostgresql.NewServer(ctx, name, &dbforpostgresql.ServerArgs{
		Location:                   pulumi.String(location),
		ResourceGroupName:          pulumi.String(resourceGroupName),
		AdministratorLogin:         pulumi.String(adminLogin),
		AdministratorLoginPassword: database.AdminPassword,
		Version:                    pulumi.String(version),
		Sku: &dbforpostgresql.SkuArgs{
			Name: pulumi.String("Standard_B1ms"),
			Tier: pulumi.String("Burstable"),
		},
		Storage: &dbforpostgresql.StorageArgs{
			StorageSizeGB: pulumi.IntPtr(storageGB),
			Type:          pulumi.StringPtr("Premium_LRS"),
			AutoGrow:      pulumi.StringPtr("Enabled"),
		},
		Backup: &dbforpostgresql.BackupTypeArgs{
			BackupRetentionDays: pulumi.IntPtr(7),
			GeoRedundantBackup:  pulumi.StringPtr("Disabled"),
		},
		HighAvailability: &dbforpostgresql.HighAvailabilityArgs{
			Mode: pulumi.StringPtr("Disabled"),
		},
		Tags: toStringMap(tags),
	})
	if err != nil {
		return nil, err
	}

	_, err = dbforpostgresql.NewFirewallRule(ctx, name+"-allow-azure", &dbforpostgresql.FirewallRuleArgs{
		ResourceGroupName: pulumi.String(resourceGroupName),
		ServerName:        server.Name,
		StartIpAddress:    pulumi.String("0.0.0.0"),
		EndIpAddress:      pulumi.String("0.0.0.0"),
	})
	if err != nil {
		return nil, fmt.Errorf("create postgres firewall rule: %w", err)
	}

	return server, nil
}
