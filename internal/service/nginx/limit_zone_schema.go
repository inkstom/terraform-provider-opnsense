package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type limitZoneResourceModel struct {
	Description types.String `tfsdk:"description"`
	Key         types.String `tfsdk:"key"`
	RateUnit    types.String `tfsdk:"rate_unit"`
	Size        types.Int64  `tfsdk:"size"`
	Rate        types.Int64  `tfsdk:"rate"`

	Id types.String `tfsdk:"id"`
}

func limitZoneResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An nginx shared memory zone for request and connection limits (Services > Nginx > Configuration > Access > Limit Zones). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"description": schema.StringAttribute{MarkdownDescription: "Description.", Required: true},
			"key":         optString("Key. One of `binary_remote_addr`.", "binary_remote_addr", stringvalidator.OneOf("binary_remote_addr")),
			"rate_unit":   optString("Rate Unit. One of `r/s`, `r/m`.", "r/s", stringvalidator.OneOf("r/s", "r/m")),
			"size":        optIntDefault("Size of the shared memory zone in megabytes.", 10, int64validator.AtLeast(1)),
			"rate":        optIntDefault("Rate.", 20, int64validator.AtLeast(1)),
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the limit zone.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertLimitZoneSchemaToStruct(d *limitZoneResourceModel) (*nginx.LimitZone, error) {
	return &nginx.LimitZone{
		Description: d.Description.ValueString(),
		Key:         api.SelectedMap(d.Key.ValueString()),
		RateUnit:    api.SelectedMap(d.RateUnit.ValueString()),
		Size:        tools.Int64ToString(d.Size.ValueInt64()),
		Rate:        tools.Int64ToString(d.Rate.ValueInt64()),
	}, nil
}

func convertLimitZoneStructToSchema(d *nginx.LimitZone) (*limitZoneResourceModel, error) {
	return &limitZoneResourceModel{
		Description: types.StringValue(d.Description),
		Key:         types.StringValue(d.Key.String()),
		RateUnit:    types.StringValue(d.RateUnit.String()),
		Size:        types.Int64Value(tools.StringToInt64(d.Size)),
		Rate:        types.Int64Value(tools.StringToInt64(d.Rate)),
	}, nil
}
