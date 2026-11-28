package cove

import (
	"fmt"

	"github.com/pulumi/pulumi-azure-native-sdk/dbforpostgresql/v3"
	"github.com/pulumi/pulumi-azure-native-sdk/resources/v3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func newPostgres(ctx *pulumi.Context, name string, resourceGroup *resources.ResourceGroup, location string, database DatabaseArgs, tags map[string]string) (*dbforpostgresql.Server, error) {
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
		ResourceGroupName:          resourceGroup.Name,
		AdministratorLogin:         pulumi.String(adminLogin),
		AdministratorLoginPassword: database.AdminPassword,
		Version:                    pulumi.String(version),
		Sku: &dbforpostgresql.SkuArgs{
			Name: pulumi.String("Standard_B2s"),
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
		ResourceGroupName: resourceGroup.Name,
		ServerName:        server.Name,
		StartIpAddress:    pulumi.String("0.0.0.0"),
		EndIpAddress:      pulumi.String("0.0.0.0"),
	})
	if err != nil {
		return nil, fmt.Errorf("create postgres firewall rule: %w", err)
	}

	_, err = dbforpostgresql.NewDatabase(ctx, name+"-db", &dbforpostgresql.DatabaseArgs{
		ResourceGroupName: resourceGroup.Name,
		ServerName:        server.Name,
		DatabaseName:      pulumi.StringPtr(database.Name),
	}, pulumi.DependsOn([]pulumi.Resource{server}))
	if err != nil {
		return nil, fmt.Errorf("create postgres database: %w", err)
	}

	return server, nil
}
