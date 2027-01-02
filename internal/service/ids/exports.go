package ids

import (
	"context"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		generic.NewSingletonResource(settingsDefinition),
		generic.NewResource(rulesetDefinition),
		generic.NewResource(policyDefinition),
		generic.NewResource(userRuleDefinition),
		generic.NewResource(ruleAdjustmentDefinition),
	}
}

func DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		generic.NewDataSource(settingsDefinition),
		generic.NewDataSource(rulesetDefinition),
		generic.NewDataSource(policyDefinition),
		generic.NewDataSource(userRuleDefinition),
		generic.NewDataSource(ruleAdjustmentDefinition),
	}
}
