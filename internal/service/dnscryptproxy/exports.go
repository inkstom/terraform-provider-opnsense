package dnscryptproxy

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewSingletonResource(dnsblDefinition),
		generic.NewResource(serverDefinition),
		generic.NewResource(forwarderDefinition),
		generic.NewResource(overrideDefinition),
		generic.NewResource(whitelistDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(dnsblDefinition),
		generic.NewDataSource(serverDefinition),
		generic.NewDataSource(forwarderDefinition),
		generic.NewDataSource(overrideDefinition),
		generic.NewDataSource(whitelistDefinition),
	}
}
