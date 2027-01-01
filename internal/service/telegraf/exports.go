package telegraf

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewSingletonResource(inputDefinition),
		generic.NewSingletonResource(outputDefinition),
		generic.NewResource(tagDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(inputDefinition),
		generic.NewDataSource(outputDefinition),
		generic.NewDataSource(tagDefinition),
	}
}
