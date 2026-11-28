package cove

import (
	"github.com/pulumi/pulumi-azure-native-sdk/operationalinsights/v3"
	"github.com/pulumi/pulumi-azure-native-sdk/resources/v3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func newWorkspace(ctx *pulumi.Context, name, resourceGroupName string, resourceGroup *resources.ResourceGroup, location string, tags map[string]string) (*operationalinsights.Workspace, pulumi.StringOutput, error) {
	workspace, err := operationalinsights.NewWorkspace(ctx, name, &operationalinsights.WorkspaceArgs{
		Location:          pulumi.String(location),
		ResourceGroupName: resourceGroup.Name,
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
		return nil, pulumi.StringOutput{}, err
	}

	keys := operationalinsights.GetWorkspaceSharedKeysOutput(ctx, operationalinsights.GetWorkspaceSharedKeysOutputArgs{
		ResourceGroupName: resourceGroup.Name,
		WorkspaceName:     workspace.Name,
	})

	sharedKey := keys.PrimarySharedKey().ApplyT(func(value *string) string {
		if value == nil {
			return ""
		}
		return *value
	}).(pulumi.StringOutput)

	return workspace, sharedKey, nil
}
