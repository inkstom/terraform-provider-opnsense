package freeradius

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewResource(clientDefinition),
		generic.NewResource(avpairDefinition),
		generic.NewResource(userDefinition),
		generic.NewResource(homeServerDefinition),
		generic.NewResource(homeServerPoolDefinition),
		generic.NewResource(realmDefinition),
		generic.NewResource(dhcpPoolDefinition),
		generic.NewResource(dhcpLeaseDefinition),
		generic.NewResource(ldapGroupDefinition),
		generic.NewSingletonResource(settingsDefinition),
		generic.NewSingletonResource(eapDefinition),
		generic.NewSingletonResource(ldapDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(clientDefinition),
		generic.NewDataSource(avpairDefinition),
		generic.NewDataSource(userDefinition),
		generic.NewDataSource(homeServerDefinition),
		generic.NewDataSource(homeServerPoolDefinition),
		generic.NewDataSource(realmDefinition),
		generic.NewDataSource(dhcpPoolDefinition),
		generic.NewDataSource(dhcpLeaseDefinition),
		generic.NewDataSource(ldapGroupDefinition),
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(eapDefinition),
		generic.NewDataSource(ldapDefinition),
	}
}
