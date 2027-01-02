package nginx

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewResource(upstreamServerDefinition),
		generic.NewResource(upstreamDefinition),
		generic.NewResource(locationDefinition),
		generic.NewResource(httpServerDefinition),
		generic.NewResource(streamServerDefinition),
		generic.NewResource(syslogTargetDefinition),
		generic.NewResource(tlsFingerprintDefinition),
		generic.NewResource(limitZoneDefinition),
		generic.NewResource(cachePathDefinition),
		generic.NewResource(credentialDefinition),
		generic.NewResource(userListDefinition),
		generic.NewResource(errorPageDefinition),
		generic.NewResource(securityHeaderDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(upstreamServerDefinition),
		generic.NewDataSource(upstreamDefinition),
		generic.NewDataSource(locationDefinition),
		generic.NewDataSource(httpServerDefinition),
		generic.NewDataSource(streamServerDefinition),
		generic.NewDataSource(syslogTargetDefinition),
		generic.NewDataSource(tlsFingerprintDefinition),
		generic.NewDataSource(limitZoneDefinition),
		generic.NewDataSource(cachePathDefinition),
		generic.NewDataSource(credentialDefinition),
		generic.NewDataSource(userListDefinition),
		generic.NewDataSource(errorPageDefinition),
		generic.NewDataSource(securityHeaderDefinition),
	}
}
