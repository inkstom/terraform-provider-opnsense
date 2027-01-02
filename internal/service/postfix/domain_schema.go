package postfix

import (
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type domainResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Domain      types.String `tfsdk:"domain"`
	Destination types.String `tfsdk:"destination"`

	Id types.String `tfsdk:"id"`
}

func domainResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Postfix relay domain and its next hop (Services > Postfix > Domains). Requires the `os-postfix` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     tools.OptBool("This will enable or disable domain routing for this entry.", true),
			"domain":      schema.StringAttribute{MarkdownDescription: "Set the unique domain name to relay for.", Required: true},
			"destination": optString("Set the IP or FQDN to where to send the mails to. Empty means MX will be used. You can also add custom ports via :225 or disable MX lookup via squared brackets."),
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the domain.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertDomainSchemaToStruct(d *domainResourceModel) (*postfix.Domain, error) {
	return &postfix.Domain{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		DomainName:  d.Domain.ValueString(),
		Destination: d.Destination.ValueString(),
	}, nil
}

func convertDomainStructToSchema(d *postfix.Domain) (*domainResourceModel, error) {
	return &domainResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Domain:      types.StringValue(d.DomainName),
		Destination: types.StringValue(d.Destination),
	}, nil
}
