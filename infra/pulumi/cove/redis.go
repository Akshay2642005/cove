package cove

import (
	"github.com/pulumi/pulumi-azure-native-sdk/redis/v3"
	"github.com/pulumi/pulumi-azure-native-sdk/resources/v3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func newRedis(ctx *pulumi.Context, name string, resourceGroup *resources.ResourceGroup, location string, capacity int, tags map[string]string) (*redis.Redis, pulumi.Output, error) {
	if capacity < 0 {
		capacity = 0
	}

	cache, err := redis.NewRedis(ctx, name, &redis.RedisArgs{
		Location:          pulumi.String(location),
		ResourceGroupName: resourceGroup.Name,
		Sku: &redis.SkuArgs{
			Name:     pulumi.String("Basic"),
			Family:   pulumi.String("C"),
			Capacity: pulumi.Int(capacity),
		},
		MinimumTlsVersion:   pulumi.String("1.2"),
		EnableNonSslPort:    pulumi.Bool(false),
		PublicNetworkAccess: pulumi.String("Enabled"),
		RedisVersion:        pulumi.String("6.0"),
		Tags:                toStringMap(tags),
	})
	if err != nil {
		return nil, nil, err
	}

	password := pulumi.ToSecret(cache.AccessKeys.PrimaryKey())
	return cache, password, nil
}
