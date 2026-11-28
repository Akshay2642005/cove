package cove

import "github.com/pulumi/pulumi/sdk/v3/go/pulumi"

// PlatformOutputs contains the values needed to use and verify a Cove deployment.
type PlatformOutputs struct {
	AppURL            pulumi.StringOutput
	FQDN              pulumi.StringOutput
	ResourceGroupName pulumi.StringOutput
	AppName           pulumi.StringOutput
	PostgresHost      pulumi.StringOutput
	RedisHost         pulumi.StringOutput
	WorkspaceID       pulumi.StringOutput
}

// AppOutputs contains the values for a Container Apps deployment.
type AppOutputs struct {
	AppURL        pulumi.StringOutput
	FQDN          pulumi.StringOutput
	EnvironmentID pulumi.StringOutput
	AppName       pulumi.StringOutput
}
