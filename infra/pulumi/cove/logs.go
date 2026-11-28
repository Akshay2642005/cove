package cove

import (
	"github.com/pulumi/pulumi-azure-native-sdk/operationalinsights/v3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func newWorkspace(ctx *pulumi.Context, name, resourceGroupName, location string, tags map[string]string) (*operationalinsights.Workspace, *operationalinsights.GetWorkspaceSharedKeysResult, error) {
	workspace, err := operationalinsights.NewWorkspace(ctx, name, &operationalinsights.WorkspaceArgs{
		Location:          pulumi.String(location),
		ResourceGroupName: pulumi.String(resourceGroupName),
		Sku: &operationalinsights.WorkspaceSkuArgs{
			Name: pulumi.String("PerGB2018"),
		},
		RetentionInDays: pulumi.IntPtr(30),
		WorkspaceCapping: &operationalinsights.WorkspaceCappingArgs{
			DailyQuotaGb: pulumi.Float64Ptr(1),
		},
		Tags: toStringMap(tags),
	})
	if err != nil {
		return nil, nil, err
	}

	keys, err := operationalinsights.GetWorkspaceSharedKeys(ctx, &operationalinsights.GetWorkspaceSharedKeysArgs{
		ResourceGroupName: resourceGroupName,
		WorkspaceName:     name,
	})
	if err != nil {
		return nil, nil, err
	}

	return workspace, keys, nil
}
