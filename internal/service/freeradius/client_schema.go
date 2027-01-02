package freeradius

import (
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type clientResourceModel struct {
	Enabled                     types.Bool   `tfsdk:"enabled"`
	Name                        types.String `tfsdk:"name"`
	Secret                      types.String `tfsdk:"secret"`
	IPAddress                   types.String `tfsdk:"ip_address"`
	RequireMessageAuthenticator types.Bool   `tfsdk:"require_message_authenticator"`

	Id types.String `tfsdk:"id"`
}

func clientResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A RADIUS client (NAS) allowed to query the server (Services > FreeRADIUS > Clients). OPNsense returns the secret in plain text. Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":                       tools.OptBool("This will enable or disable the client config.", true),
			"name":                          schema.StringAttribute{MarkdownDescription: "Set the \"shortname\" for the client.", Required: true},
			"secret":                        schema.StringAttribute{MarkdownDescription: "Set the shared secret for the client. Must match on both sides.", Required: true, Sensitive: true},
			"ip_address":                    optString("Set the IP address of the remote client or the complete network like 10.10.10.0/24.", ""),
			"require_message_authenticator": tools.OptBool("RFC 5080 suggests that all clients should include it in an Access-Request. If the server requires it (option checked) and the client does not, then the packet will be silently discarded.", false),
			"id":                            schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the client.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertClientSchemaToStruct(d *clientResourceModel) (*freeradius.Client, error) {
	return &freeradius.Client{
		Enabled:   tools.BoolToString(d.Enabled.ValueBool()),
		Name:      d.Name.ValueString(),
		Secret:    d.Secret.ValueString(),
		IP:        d.IPAddress.ValueString(),
		RequireMA: tools.BoolToString(d.RequireMessageAuthenticator.ValueBool()),
	}, nil
}

func convertClientStructToSchema(d *freeradius.Client) (*clientResourceModel, error) {
	return &clientResourceModel{
		Enabled:                     types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:                        types.StringValue(d.Name),
		Secret:                      types.StringValue(d.Secret),
		IPAddress:                   types.StringValue(d.IP),
		RequireMessageAuthenticator: types.BoolValue(tools.StringToBool(d.RequireMA)),
	}, nil
}
