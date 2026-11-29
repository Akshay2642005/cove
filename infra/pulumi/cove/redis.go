package cove

import (
	"strconv"

	"github.com/pulumi/pulumi-azure-native-sdk/redisenterprise/v3"
	"github.com/pulumi/pulumi-azure-native-sdk/resources/v3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func newRedis(ctx *pulumi.Context, name string, resourceGroup *resources.ResourceGroup, location string, tags map[string]string) (*redisenterprise.RedisEnterprise, pulumi.StringOutput, error) {
	cluster, err := redisenterprise.NewRedisEnterprise(ctx, name, &redisenterprise.RedisEnterpriseArgs{
		Location:          pulumi.String(location),
		ResourceGroupName: resourceGroup.Name,
		Sku: &redisenterprise.SkuArgs{
			Name: pulumi.String("Balanced_B0"),
		},
		MinimumTlsVersion:   pulumi.String("1.2"),
		PublicNetworkAccess: pulumi.String("Enabled"),
		Tags:                toStringMap(tags),
	})
	if err != nil {
		return nil, pulumi.StringOutput{}, err
	}

	database, err := redisenterprise.NewDatabase(ctx, name+"-default", &redisenterprise.DatabaseArgs{
		ClusterName:              cluster.Name,
		ResourceGroupName:        resourceGroup.Name,
		DatabaseName:             pulumi.StringPtr("default"),
		ClientProtocol:           pulumi.StringPtr("Encrypted"),
		AccessKeysAuthentication: pulumi.StringPtr("Enabled"),
		Port:                     pulumi.IntPtr(10000),
	})
	if err != nil {
		return nil, pulumi.StringOutput{}, err
	}

	keys := redisenterprise.ListDatabaseKeysOutput(ctx, redisenterprise.ListDatabaseKeysOutputArgs{
		ClusterName:       cluster.Name,
		DatabaseName:      database.Name,
		ResourceGroupName: resourceGroup.Name,
	})

	port := database.Port.ApplyT(func(value *int) string {
		if value == nil {
			return "10000"
		}
		return strconv.Itoa(*value)
	}).(pulumi.StringOutput)

	_ = port
	password := pulumi.ToSecret(keys.PrimaryKey()).(pulumi.StringOutput)
	return cluster, password, nil
}
