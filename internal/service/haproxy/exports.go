package haproxy

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(serverDefinition),
		generic.NewResource(backendDefinition),
		generic.NewResource(conditionDefinition),
		generic.NewResource(ruleDefinition),
		generic.NewResource(frontendDefinition),
		newFrontendRulesResource,
		generic.NewResource(userDefinition),
		generic.NewResource(groupDefinition),
		generic.NewResource(healthCheckDefinition),
		generic.NewResource(errorFileDefinition),
		generic.NewResource(luaScriptDefinition),
		generic.NewResource(mapFileDefinition),
		generic.NewResource(cpuAffinityDefinition),
		generic.NewResource(fastcgiApplicationDefinition),
		generic.NewResource(resolverDefinition),
		generic.NewResource(mailerDefinition),
		generic.NewSingletonResource(settingsDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(serverDefinition),
		generic.NewDataSource(backendDefinition),
		generic.NewDataSource(conditionDefinition),
		generic.NewDataSource(ruleDefinition),
		generic.NewDataSource(frontendDefinition),
		generic.NewDataSource(userDefinition),
		generic.NewDataSource(groupDefinition),
		generic.NewDataSource(healthCheckDefinition),
		generic.NewDataSource(errorFileDefinition),
		generic.NewDataSource(luaScriptDefinition),
		generic.NewDataSource(mapFileDefinition),
		generic.NewDataSource(cpuAffinityDefinition),
		generic.NewDataSource(fastcgiApplicationDefinition),
		generic.NewDataSource(resolverDefinition),
		generic.NewDataSource(mailerDefinition),
		generic.NewDataSource(settingsDefinition),
	}
}
