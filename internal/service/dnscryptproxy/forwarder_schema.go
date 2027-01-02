package dnscryptproxy

import (
	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type forwarderResourceModel struct {
	Enabled   types.Bool   `tfsdk:"enabled"`
	Domain    types.String `tfsdk:"domain"`
	DNSServer types.String `tfsdk:"dns_server"`

	Id types.String `tfsdk:"id"`
}

func forwarderResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A DNSCrypt-Proxy forwarding rule (Services > DNSCrypt-Proxy > Configuration > Forwarders). Requires the `os-dnscrypt-proxy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":    tools.OptBool("This will enable or disable this forward.", true),
			"domain":     schema.StringAttribute{MarkdownDescription: "Set the domain, e.g. example.com.", Required: true},
			"dns_server": schema.StringAttribute{MarkdownDescription: "Set the IP address or hostname to forward the domain to.", Required: true},
			"id":         schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the forwarder.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertForwarderSchemaToStruct(d *forwarderResourceModel) (*dnscryptproxy.Forward, error) {
	return &dnscryptproxy.Forward{
		Enabled:   tools.BoolToString(d.Enabled.ValueBool()),
		Domain:    d.Domain.ValueString(),
		DnsServer: d.DNSServer.ValueString(),
	}, nil
}

func convertForwarderStructToSchema(d *dnscryptproxy.Forward) (*forwarderResourceModel, error) {
	return &forwarderResourceModel{
		Enabled:   types.BoolValue(tools.StringToBool(d.Enabled)),
		Domain:    types.StringValue(d.Domain),
		DNSServer: types.StringValue(d.DnsServer),
	}, nil
}
