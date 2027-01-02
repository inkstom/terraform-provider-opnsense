package postfix

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewSingletonResource(antispamDefinition),
		generic.NewResource(domainDefinition),
		generic.NewResource(recipientDefinition),
		generic.NewResource(recipientBccDefinition),
		generic.NewResource(senderDefinition),
		generic.NewResource(senderBccDefinition),
		generic.NewResource(senderCanonicalDefinition),
		generic.NewResource(addressRewriteDefinition),
		generic.NewResource(headerCheckDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(antispamDefinition),
		generic.NewDataSource(domainDefinition),
		generic.NewDataSource(recipientDefinition),
		generic.NewDataSource(recipientBccDefinition),
		generic.NewDataSource(senderDefinition),
		generic.NewDataSource(senderBccDefinition),
		generic.NewDataSource(senderCanonicalDefinition),
		generic.NewDataSource(addressRewriteDefinition),
		generic.NewDataSource(headerCheckDefinition),
	}
}
