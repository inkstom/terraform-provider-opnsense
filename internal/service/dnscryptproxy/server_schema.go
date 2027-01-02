package dnscryptproxy

import (
	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type serverResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Name    types.String `tfsdk:"name"`
	Stamp   types.String `tfsdk:"stamp"`

	Id types.String `tfsdk:"id"`
}

func serverResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A DNSCrypt-Proxy server stamp (Services > DNSCrypt-Proxy > Configuration > Servers). Requires the `os-dnscrypt-proxy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.OptBool("This will enable or disable the server stamp.", true),
			"name":    schema.StringAttribute{MarkdownDescription: "Set the name of the stamp.", Required: true},
			"stamp":   schema.StringAttribute{MarkdownDescription: "Set the SDNS stamp without sdns:// prefix.", Required: true},
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the server.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertServerSchemaToStruct(d *serverResourceModel) (*dnscryptproxy.Server, error) {
	return &dnscryptproxy.Server{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		Name:    d.Name.ValueString(),
		Stamp:   d.Stamp.ValueString(),
	}, nil
}

func convertServerStructToSchema(d *dnscryptproxy.Server) (*serverResourceModel, error) {
	return &serverResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:    types.StringValue(d.Name),
		Stamp:   types.StringValue(d.Stamp),
	}, nil
}
