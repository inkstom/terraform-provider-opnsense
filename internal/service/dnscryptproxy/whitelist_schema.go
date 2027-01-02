package dnscryptproxy

import (
	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type whitelistResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func whitelistResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A DNSCrypt-Proxy whitelist entry (Services > DNSCrypt-Proxy > Configuration > Whitelists). Requires the `os-dnscrypt-proxy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     tools.OptBool("This will enable or disable the whitelist entry.", true),
			"name":        schema.StringAttribute{MarkdownDescription: "Set the domain, IP or expression to whitelist, e.g. ads.* or *.example.com.", Required: true},
			"description": optString("Optional comment field."),
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the whitelist.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertWhitelistSchemaToStruct(d *whitelistResourceModel) (*dnscryptproxy.Whitelist, error) {
	return &dnscryptproxy.Whitelist{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Name:        d.Name.ValueString(),
		Description: d.Description.ValueString(),
	}, nil
}

func convertWhitelistStructToSchema(d *dnscryptproxy.Whitelist) (*whitelistResourceModel, error) {
	return &whitelistResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:        types.StringValue(d.Name),
		Description: types.StringValue(d.Description),
	}, nil
}
