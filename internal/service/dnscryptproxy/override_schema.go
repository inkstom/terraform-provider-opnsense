package dnscryptproxy

import (
	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type overrideResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Name        types.String `tfsdk:"name"`
	Destination types.String `tfsdk:"destination"`

	Id types.String `tfsdk:"id"`
}

func overrideResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A DNSCrypt-Proxy cloaking rule (Services > DNSCrypt-Proxy > Configuration > Overrides). Requires the `os-dnscrypt-proxy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     tools.OptBool("This will enable or disable this override.", true),
			"name":        schema.StringAttribute{MarkdownDescription: "Set the name to override, e.g. www.google.*.", Required: true},
			"destination": schema.StringAttribute{MarkdownDescription: "Set target name to what to resolve.", Required: true},
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the override.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertOverrideSchemaToStruct(d *overrideResourceModel) (*dnscryptproxy.Cloak, error) {
	return &dnscryptproxy.Cloak{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Name:        d.Name.ValueString(),
		Destination: d.Destination.ValueString(),
	}, nil
}

func convertOverrideStructToSchema(d *dnscryptproxy.Cloak) (*overrideResourceModel, error) {
	return &overrideResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:        types.StringValue(d.Name),
		Destination: types.StringValue(d.Destination),
	}, nil
}
