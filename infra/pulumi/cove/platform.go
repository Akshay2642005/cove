package cove

import (
	"fmt"
	"time"

	"github.com/pulumi/pulumi-azure-native-sdk/consumption/v3"
	"github.com/pulumi/pulumi-azure-native-sdk/resources/v3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func NewPlatform(ctx *pulumi.Context, name string, args *PlatformArgs, opts ...pulumi.ResourceOption) (*PlatformOutputs, error) {
	if args == nil {
		return nil, fmt.Errorf("platform args are required")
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

	database := args.Database
	if database.AdminLogin == "" {
		database.AdminLogin = "coveadmin"
	}
	if database.Name == "" {
		database.Name = "cove"
	}
	if database.Version == "" {
		database.Version = "16"
	}
	if database.StorageGB <= 0 {
		database.StorageGB = 32
	}

	tags := toStringMap(args.Tags)
	stackName := ctx.Stack()
	resourceGroupName := fmt.Sprintf("cove-%s-rg", stackName)

	resourceGroup, err := resources.NewResourceGroup(ctx, resourceGroupName, &resources.ResourceGroupArgs{
		Location:            pulumi.String(location),
		ResourceGroupName:   pulumi.String(resourceGroupName),
		Tags:                tags,
	}, opts...)
	if err != nil {
		return nil, fmt.Errorf("create resource group: %w", err)
	}

	postgresName := fmt.Sprintf("cove-postgres-%s", stackName)
	postgresServer, err := newPostgres(ctx, postgresName, resourceGroup, location, database, args.Tags)
	if err != nil {
		return nil, fmt.Errorf("create postgres: %w", err)
	}

	redisName := fmt.Sprintf("cove-redis-%s", stackName)
	redisCache, redisPassword, err := newRedis(ctx, redisName, resourceGroup, location, args.Tags)
	if err != nil {
		return nil, fmt.Errorf("create redis: %w", err)
	}

	workspaceName := fmt.Sprintf("cove-logs-%s", stackName)
	workspace, sharedKey, err := newWorkspace(ctx, workspaceName, resourceGroupName, resourceGroup, location, args.Tags)
	if err != nil {
		return nil, fmt.Errorf("create log analytics workspace: %w", err)
	}
	logAnalytics := &LogAnalyticsArgs{
		CustomerID: workspace.CustomerId,
		SharedKey:  sharedKey,
	}

	appName := fmt.Sprintf("cove-%s", stackName)
	appOpts := append([]pulumi.ResourceOption{}, opts...)
	appOpts = append(appOpts, pulumi.DependsOn([]pulumi.Resource{resourceGroup}))

	appOutputs, err := NewApp(ctx, appName, &AppArgs{
		Location:          location,
		Image:             args.Image,
		CPU:               cpu,
		Memory:            memory,
		MinReplicas:       minReplicas,
		MaxReplicas:       maxReplicas,
		ResourceGroupName: resourceGroup.Name,
		DatabaseHost:      postgresServer.FullyQualifiedDomainName,
		DatabasePort:      5432,
		DatabaseUser:      database.AdminLogin,
		DatabasePassword:  args.Database.AdminPassword,
		DatabaseName:      database.Name,
		RedisAddress:      pulumi.Sprintf("%s:10000", redisCache.HostName),
		RedisPassword:     asStringInput(redisPassword),
		Secrets:           args.Secrets,
		Registry:          args.Registry,
		Tags:              args.Tags,
		LogAnalytics:      logAnalytics,
	}, appOpts...)
	if err != nil {
		return nil, fmt.Errorf("create container app: %w", err)
	}

	if args.Budget != nil && args.Budget.Enabled {
		budgetName := fmt.Sprintf("cove-budget-%s", stackName)
		now := time.Now().UTC()
		startDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		endDate := startDate.AddDate(1, 0, 0)

		emails := args.Budget.NotificationEmails
		notification := consumption.NotificationArgs{
			Enabled:       pulumi.Bool(true),
			Operator:      pulumi.String("GreaterThanOrEqualTo"),
			Threshold:     pulumi.Float64(80),
			ThresholdType: pulumi.StringPtr("Actual"),
		}
		if len(emails) > 0 {
			notification.ContactEmails = pulumi.ToStringArray(emails)
		} else {
			notification.ContactRoles = pulumi.ToStringArray([]string{"Owner"})
		}

		_, err = consumption.NewBudget(ctx, budgetName, &consumption.BudgetArgs{
			BudgetName: pulumi.StringPtr(budgetName),
			Amount:     pulumi.Float64(args.Budget.Amount),
			Category:   pulumi.String("Cost"),
			TimeGrain:  pulumi.String("Monthly"),
			Scope:      resourceGroup.ID().ToStringOutput(),
			TimePeriod: &consumption.BudgetTimePeriodArgs{
				StartDate: pulumi.String(startDate.Format("2006-01-02T15:04:05Z")),
				EndDate:   pulumi.StringPtr(endDate.Format("2006-01-02T15:04:05Z")),
			},
			Notifications: consumption.NotificationMap{
				"actual80": notification,
				"actual100": consumption.NotificationArgs{
					Enabled:       pulumi.Bool(true),
					Operator:      pulumi.String("GreaterThanOrEqualTo"),
					Threshold:     pulumi.Float64(100),
					ThresholdType: pulumi.StringPtr("Actual"),
					ContactEmails: notification.ContactEmails,
					ContactRoles:  notification.ContactRoles,
				},
			},
		}, opts...)
		if err != nil {
			return nil, fmt.Errorf("create budget: %w", err)
		}
	}

	return &PlatformOutputs{
		AppURL:            appOutputs.AppURL,
		FQDN:              appOutputs.FQDN,
		ResourceGroupName: resourceGroup.Name.ToStringOutput(),
		AppName:           appOutputs.AppName,
		PostgresHost:      postgresServer.FullyQualifiedDomainName,
		RedisHost:         redisCache.HostName,
		WorkspaceID:       workspace.ID().ToStringOutput(),
	}, nil
}

func asStringInput(v pulumi.Output) pulumi.StringInput {
	if si, ok := v.(pulumi.StringInput); ok {
		return si
	}
	return nil
}

func toStringMap(tags map[string]string) pulumi.StringMap {
	result := pulumi.StringMap{}
	for key, value := range tags {
		result[key] = pulumi.String(value)
	}
	return result
}
