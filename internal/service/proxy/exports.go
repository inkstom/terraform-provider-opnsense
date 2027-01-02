package proxy

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewResource(remoteBlacklistDefinition),
		generic.NewResource(pacProxyDefinition),
		generic.NewResource(pacMatchDefinition),
		generic.NewResource(pacRuleDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(remoteBlacklistDefinition),
		generic.NewDataSource(pacProxyDefinition),
		generic.NewDataSource(pacMatchDefinition),
		generic.NewDataSource(pacRuleDefinition),
	}
}
