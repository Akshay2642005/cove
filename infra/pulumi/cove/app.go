package cove

import (
	"fmt"
	"strconv"

	"github.com/pulumi/pulumi-azure-native-sdk/app/v3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func NewApp(ctx *pulumi.Context, name string, args *AppArgs, opts ...pulumi.ResourceOption) (*AppOutputs, error) {
	if args == nil {
		return nil, fmt.Errorf("app args are required")
	}
	if args.ResourceGroupName == nil {
		return nil, fmt.Errorf("resource group name is required")
	}

	location := args.Location
	if location == "" {
		location = "centralindia"
	}
	cpu := args.CPU
	if cpu <= 0 {
		cpu = 0.25
	}
	memory := args.Memory
	if memory == "" {
		memory = "0.5Gi"
	}
	minReplicas := args.MinReplicas
	maxReplicas := args.MaxReplicas
	if maxReplicas <= 0 {
		maxReplicas = 1
	}
	databasePort := args.DatabasePort
	if databasePort <= 0 {
		databasePort = 5432
	}

	tags := toStringMap(args.Tags)

	var appLogs *app.AppLogsConfigurationArgs
	if args.LogAnalytics != nil {
		appLogs = &app.AppLogsConfigurationArgs{
			Destination: pulumi.String("log-analytics"),
			LogAnalyticsConfiguration: &app.LogAnalyticsConfigurationArgs{
				CustomerId: args.LogAnalytics.CustomerID,
				SharedKey:  args.LogAnalytics.SharedKey,
			},
		}
	}

	managedEnvironment, err := app.NewManagedEnvironment(ctx, name+"-env", &app.ManagedEnvironmentArgs{
		Location:             pulumi.String(location),
		ResourceGroupName:    args.ResourceGroupName,
		AppLogsConfiguration: appLogs,
		Tags:                 tags,
	}, opts...)
	if err != nil {
		return nil, fmt.Errorf("create managed environment: %w", err)
	}

	secrets := app.SecretArray{}
	addSecret := func(secretName string, value pulumi.StringInput) {
		if value != nil {
			secrets = append(secrets, app.SecretArgs{
				Name:  pulumi.String(secretName),
				Value: value,
			})
		}
	}
	addSecret("db-password", args.DatabasePassword)
	addSecret("redis-password", args.RedisPassword)
	addSecret("auth-secret-key", args.Secrets.AuthSecretKey)
	addSecret("auth-encryption-key", args.Secrets.AuthEncryptionKey)
	addSecret("resend-api-key", args.Secrets.ResendAPIKey)
	if args.Registry.Username != "" && args.Registry.Password != nil {
		addSecret("registry-password", args.Registry.Password)
	}

	envVars := app.EnvironmentVarArray{
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_PRIMARY__ENV"), Value: pulumi.StringPtr("staging")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__PORT"), Value: pulumi.StringPtr("8080")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__READ_TIMEOUT"), Value: pulumi.StringPtr("30")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__WRITE_TIMEOUT"), Value: pulumi.StringPtr("30")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__IDLE_TIMEOUT"), Value: pulumi.StringPtr("60")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__CORS_ALLOWED_ORIGINS"), Value: pulumi.StringPtr("*")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__SHUTDOWN_TIMEOUT"), Value: pulumi.StringPtr("30")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__DRAIN_TIMEOUT"), Value: pulumi.StringPtr("15")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__COMPRESSION"), Value: pulumi.StringPtr("true")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__REQUEST_TIMEOUT"), Value: pulumi.StringPtr("10")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__SECURITY_HSTS"), Value: pulumi.StringPtr("0")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_SERVER__REQUEST_BODY_LOG"), Value: pulumi.StringPtr("false")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__MAX_OPEN_CONNS"), Value: pulumi.StringPtr("25")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__MAX_IDLE_CONNS"), Value: pulumi.StringPtr("25")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__CONN_MAX_LIFETIME"), Value: pulumi.StringPtr("300")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__CONN_MAX_IDLE_TIME"), Value: pulumi.StringPtr("300")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__CONNECT_RETRIES"), Value: pulumi.StringPtr("3")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__CONNECT_RETRY_DELAY"), Value: pulumi.StringPtr("2")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__HOST"), Value: args.DatabaseHost},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__PORT"), Value: pulumi.StringPtr(strconv.Itoa(databasePort))},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__USER"), Value: pulumi.StringPtr(args.DatabaseUser)},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__PASSWORD"), SecretRef: pulumi.StringPtr("db-password")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__NAME"), Value: pulumi.StringPtr(args.DatabaseName)},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__SSL_MODE"), Value: pulumi.StringPtr("require")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DATABASE__AUTO_MIGRATE"), Value: pulumi.StringPtr("true")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_REDIS__ADDRESS"), Value: args.RedisAddress},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_REDIS__TLS_ENABLED"), Value: pulumi.StringPtr("true")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_REDIS__TLS_SKIP_VERIFY"), Value: pulumi.StringPtr("false")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_REDIS__PASSWORD"), SecretRef: pulumi.StringPtr("redis-password")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_AUTH__SECRET_KEY"), SecretRef: pulumi.StringPtr("auth-secret-key")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_AUTH__ENCRYPTION_KEY"), SecretRef: pulumi.StringPtr("auth-encryption-key")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_INTEGRATION__RESEND_API_KEY"), SecretRef: pulumi.StringPtr("resend-api-key")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS"), Value: pulumi.StringPtr("")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_OBSERVABILITY__SERVICE_NAME"), Value: pulumi.StringPtr("cove")},
		app.EnvironmentVarArgs{Name: pulumi.String("COVE_OBSERVABILITY__ENVIRONMENT"), Value: pulumi.StringPtr("staging")},
	}

	var registries app.RegistryCredentialsArray
	if args.Registry.Username != "" && args.Registry.Password != nil {
		registries = append(registries, app.RegistryCredentialsArgs{
			Server:            pulumi.String("ghcr.io"),
			Username:          pulumi.String(args.Registry.Username),
			PasswordSecretRef: pulumi.StringPtr("registry-password"),
		})
	}

	configuration := &app.ConfigurationArgs{
		Ingress: &app.IngressArgs{
			External:      pulumi.Bool(true),
			TargetPort:    pulumi.IntPtr(8080),
			Transport:     pulumi.StringPtr("auto"),
			AllowInsecure: pulumi.BoolPtr(false),
		},
		Secrets: secrets,
	}
	if len(registries) > 0 {
		configuration.Registries = app.RegistryCredentialsArray(registries)
	}

	template := &app.TemplateArgs{
		Containers: app.ContainerArray{
			app.ContainerArgs{
				Name:  pulumi.String("cove"),
				Image: pulumi.String(args.Image),
				Resources: &app.ContainerResourcesArgs{
					Cpu:    pulumi.Float64Ptr(cpu),
					Memory: pulumi.StringPtr(memory),
				},
				Env: app.EnvironmentVarArray(envVars),
			},
		},
		Scale: &app.ScaleArgs{
			MinReplicas: pulumi.IntPtr(minReplicas),
			MaxReplicas: pulumi.IntPtr(maxReplicas),
		},
	}

	containerApp, err := app.NewContainerApp(ctx, name, &app.ContainerAppArgs{
		Location:          pulumi.String(location),
		ResourceGroupName: args.ResourceGroupName,
		EnvironmentId:     managedEnvironment.ID().ToStringPtrOutput(),
		Template:          template,
		Configuration:     configuration,
		Tags:              tags,
	}, opts...)
	if err != nil {
		return nil, fmt.Errorf("create container app: %w", err)
	}

	return &AppOutputs{
		AppURL:        pulumi.Sprintf("https://%s", containerApp.LatestRevisionFqdn),
		FQDN:          containerApp.LatestRevisionFqdn,
		EnvironmentID: managedEnvironment.ID().ToStringOutput(),
		AppName:       containerApp.Name,
	}, nil
}
