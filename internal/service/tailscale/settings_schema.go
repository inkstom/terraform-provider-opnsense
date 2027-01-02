package tailscale

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "tailscale_settings"

type settingsResourceModel struct {
	Enabled            types.Bool   `tfsdk:"enabled"`
	LoginTimeout       types.Int64  `tfsdk:"login_timeout"`
	ListenPort         types.Int64  `tfsdk:"listen_port"`
	AcceptDNS          types.Bool   `tfsdk:"accept_dns"`
	AdvertiseExitNode  types.Bool   `tfsdk:"advertise_exit_node"`
	UseExitNode        types.String `tfsdk:"use_exit_node"`
	AcceptSubnetRoutes types.Bool   `tfsdk:"accept_subnet_routes"`
	SSHEnabled         types.Bool   `tfsdk:"ssh_enabled"`
	SNATSubnetRoutes   types.Bool   `tfsdk:"snat_subnet_routes"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Tailscale settings (VPN > Tailscale > Settings). Requires the `os-tailscale` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state. Advertised routes are `opnsense_tailscale_subnet` resources.",
		Attributes: map[string]schema.Attribute{
			"enabled":             tools.KeepBool("This will activate the Tailscale service. Once enabled, Tailscale contacts the login server set in `opnsense_tailscale_authentication`."),
			"login_timeout":       tools.KeepInt("Maximum time to wait for successful login, in seconds. Set to 0 to wait indefinitely, however this may prevent OPNsense booting completely if the Tailscale control plane is unavailable. The plugin default is `10`.", int64validator.AtLeast(0)),
			"listen_port":         tools.KeepInt("UDP port to listen on for WireGuard and peer-to-peer traffic. The plugin default is `41641`.", int64validator.Between(1, 65535)),
			"accept_dns":          tools.KeepBool("Accept DNS configuration from the control server."),
			"advertise_exit_node": tools.KeepBool("Offer to be an exit node for outbound internet traffic from the Tailscale network."),
			"use_exit_node": tools.KeepString("Route traffic to the specified exit node. Note that this only affects traffic routed into your Tailscale interface, which you will have to configure separately using firewall rules and hybrid outbound NAT rules. " +
				"The Tailscale IP address of an exit node the tailnet offers (OPNsense only accepts nodes the running Tailscale reports), or `\"\"` for none."),
			"accept_subnet_routes": tools.KeepBool("Accept subnet routes that other nodes advertise."),
			"ssh_enabled":          tools.KeepBool("Allow Tailscale to manage SSH connections in your tailnet."),
			"snat_subnet_routes":   tools.KeepBool("Source NAT traffic to advertised subnet routes. `false` is the plugin's Disable SNAT option: disable source NAT to disable subnet routing (experimental)."),
			"id":                   tools.SingletonID(settingsID),
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*tailscale.Settings, error) {
	return &tailscale.Settings{
		Enabled:            tools.BoolToString(d.Enabled.ValueBool()),
		LoginTimeout:       tools.Int64ToString(d.LoginTimeout.ValueInt64()),
		ListenPort:         tools.Int64ToString(d.ListenPort.ValueInt64()),
		AcceptDNS:          tools.BoolToString(d.AcceptDNS.ValueBool()),
		AdvertiseExitNode:  tools.BoolToString(d.AdvertiseExitNode.ValueBool()),
		UseExitNode:        api.SelectedMap(d.UseExitNode.ValueString()),
		AcceptSubnetRoutes: tools.BoolToString(d.AcceptSubnetRoutes.ValueBool()),
		EnableSSH:          tools.BoolToString(d.SSHEnabled.ValueBool()),
		DisableSNAT:        tools.BoolToString(!d.SNATSubnetRoutes.ValueBool()),
	}, nil
}

func convertSettingsStructToSchema(d *tailscale.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:            types.BoolValue(tools.StringToBool(d.Enabled)),
		LoginTimeout:       types.Int64Value(tools.StringToInt64(d.LoginTimeout)),
		ListenPort:         types.Int64Value(tools.StringToInt64(d.ListenPort)),
		AcceptDNS:          types.BoolValue(tools.StringToBool(d.AcceptDNS)),
		AdvertiseExitNode:  types.BoolValue(tools.StringToBool(d.AdvertiseExitNode)),
		UseExitNode:        types.StringValue(d.UseExitNode.String()),
		AcceptSubnetRoutes: types.BoolValue(tools.StringToBool(d.AcceptSubnetRoutes)),
		SSHEnabled:         types.BoolValue(tools.StringToBool(d.EnableSSH)),
		SNATSubnetRoutes:   types.BoolValue(!tools.StringToBool(d.DisableSNAT)),
		Id:                 types.StringValue(settingsID),
	}, nil
}
