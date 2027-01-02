package freeradius

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type dhcpPoolResourceModel struct {
	Enabled    types.Bool   `tfsdk:"enabled"`
	DNSServers types.Set    `tfsdk:"dns_servers"`
	Netmask    types.String `tfsdk:"netmask"`
	Gateway    types.String `tfsdk:"gateway"`

	Id types.String `tfsdk:"id"`
}

func dhcpPoolResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A FreeRADIUS DHCP pool (Services > FreeRADIUS > DHCP). Used only while `dhcp_enabled` is set in `opnsense_freeradius_settings`. Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     tools.OptBool("This will enable or disable the DHCP pool.", true),
			"dns_servers": schema.SetAttribute{MarkdownDescription: "Set a list of DNS servers for this pool.", ElementType: types.StringType, Required: true},
			"netmask":     schema.StringAttribute{MarkdownDescription: "Set the subnet mask for this pool.", Required: true},
			"gateway":     schema.StringAttribute{MarkdownDescription: "Set the gateway IP for this pool. It will be the gateway for the clients and also used as the identifier.", Required: true},
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the DHCP pool.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertDHCPPoolSchemaToStruct(d *dhcpPoolResourceModel) (*freeradius.Dhcp, error) {
	return &freeradius.Dhcp{
		Enabled:   tools.BoolToString(d.Enabled.ValueBool()),
		DNS:       api.SelectedMapList(tools.SetToStringSlice(d.DNSServers)),
		Netmask:   d.Netmask.ValueString(),
		GatewayIP: d.Gateway.ValueString(),
	}, nil
}

func convertDHCPPoolStructToSchema(d *freeradius.Dhcp) (*dhcpPoolResourceModel, error) {
	return &dhcpPoolResourceModel{
		Enabled:    types.BoolValue(tools.StringToBool(d.Enabled)),
		DNSServers: tools.StringSliceToSet(d.DNS),
		Netmask:    types.StringValue(d.Netmask),
		Gateway:    types.StringValue(d.GatewayIP),
	}, nil
}
