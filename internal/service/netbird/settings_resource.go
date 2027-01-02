package netbird

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/netbird"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "netbird_settings"

type settingsResourceModel struct {
	Enabled                   types.Bool   `tfsdk:"enabled"`
	WireguardPort             types.Int64  `tfsdk:"wireguard_port"`
	IPMapping                 types.String `tfsdk:"ip_mapping"`
	FirewallEnabled           types.Bool   `tfsdk:"firewall_enabled"`
	FirewallBlockInbound      types.Bool   `tfsdk:"firewall_block_inbound"`
	SSHEnabled                types.Bool   `tfsdk:"ssh_enabled"`
	SSHRootLogin              types.Bool   `tfsdk:"ssh_root_login"`
	SSHSFTP                   types.Bool   `tfsdk:"ssh_sftp"`
	SSHLocalPortForwarding    types.Bool   `tfsdk:"ssh_local_port_forwarding"`
	SSHRemotePortForwarding   types.Bool   `tfsdk:"ssh_remote_port_forwarding"`
	SSHAuth                   types.Bool   `tfsdk:"ssh_auth"`
	DNSEnabled                types.Bool   `tfsdk:"dns_enabled"`
	RoutingAccessLan          types.Bool   `tfsdk:"routing_access_lan"`
	RoutingAcceptClientRoutes types.Bool   `tfsdk:"routing_accept_client_routes"`
	RoutingAcceptServerRoutes types.Bool   `tfsdk:"routing_accept_server_routes"`
	RosenpassEnabled          types.Bool   `tfsdk:"rosenpass_enabled"`
	RosenpassPermissive       types.Bool   `tfsdk:"rosenpass_permissive"`
	LogLevel                  types.String `tfsdk:"log_level"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "NetBird settings (VPN > NetBird > Settings). Requires the `os-netbird` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":        tools.KeepBool("Enable NetBird. Once enabled, NetBird contacts the management service set in `opnsense_netbird_authentication`."),
			"wireguard_port": tools.KeepInt("Wireguard interface listening port. The plugin default is `51820`.", int64validator.Between(1, 65535)),
			"ip_mapping": tools.KeepString("Forces external IPs maps between local addresses and interfaces: a single IP (12.34.56.78), IP/IP (12.34.56.78/10.0.0.1) or IP/device (12.34.56.80/em1). " +
				"Leave empty for automatic mapping. The plugin's help mentions a comma-separated list, but its model accepts only one entry."),
			"firewall_enabled": tools.KeepBool("Allow the client to filter traffic with its built-in firewall. If disabled, you must assign the NetBird interface and manage firewall rules via OPNsense firewall management. " +
				"Additionally, NetBird routing and DNS may not function as intended."),
			"firewall_block_inbound":       tools.KeepBool("Block all inbound connections to the local machine from the WireGuard interface and any routed networks."),
			"ssh_enabled":                  tools.KeepBool("Allows incoming SSH connections."),
			"ssh_root_login":               tools.KeepBool("Allow root user login."),
			"ssh_sftp":                     tools.KeepBool("Enable SFTP subsystem for file transfers."),
			"ssh_local_port_forwarding":    tools.KeepBool("Allow clients to forward local ports through the server."),
			"ssh_remote_port_forwarding":   tools.KeepBool("Allow clients to request remote port forwarding."),
			"ssh_auth":                     tools.KeepBool("Enable JWT authentication for SSH connections. When disabled, allows any peer with network access."),
			"dns_enabled":                  tools.KeepBool("Allows the client to resolve and configure DNS on the host."),
			"routing_access_lan":           tools.KeepBool("Allow access to local networks (LAN) when using this peer as a routing peer or exit-node."),
			"routing_accept_client_routes": tools.KeepBool("Accept and process client routes received from the management."),
			"routing_accept_server_routes": tools.KeepBool("Enable this peer to act as a router for server routes received from the management."),
			"rosenpass_enabled":            tools.KeepBool("Enable the Rosenpass to provide post-quantum secure connections (Experimental)."),
			"rosenpass_permissive":         tools.KeepBool("Enable Rosenpass permissive mode."),
			"log_level": tools.KeepString("Set the syslog logging level. Setting a certain log level will cause all messages of the specified and more severe log levels to be logged. One of `fatal`, `error`, `warn`, `info`, `debug`, `trace`.",
				stringvalidator.OneOf("fatal", "error", "warn", "info", "debug", "trace")),
			"id": tools.SingletonID(settingsID),
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*netbird.Settings, error) {
	b := func(v types.Bool) string { return tools.BoolToString(v.ValueBool()) }
	return &netbird.Settings{
		General: netbird.SettingsGeneral{
			Enable:        b(d.Enabled),
			WireguardPort: tools.Int64ToString(d.WireguardPort.ValueInt64()),
			IPMapping:     d.IPMapping.ValueString(),
		},
		Firewall: netbird.SettingsFirewall{AllowConfig: b(d.FirewallEnabled), BlockInboundConnection: b(d.FirewallBlockInbound)},
		SSH: netbird.SettingsSSH{
			Enable:                     b(d.SSHEnabled),
			EnableRoot:                 b(d.SSHRootLogin),
			EnableSFTP:                 b(d.SSHSFTP),
			EnableLocalPortForwarding:  b(d.SSHLocalPortForwarding),
			EnableRemotePortForwarding: b(d.SSHRemotePortForwarding),
			EnableAuth:                 b(d.SSHAuth),
		},
		DNS: netbird.SettingsDNS{Enable: b(d.DNSEnabled)},
		Routing: netbird.SettingsRouting{
			AccessLan:          b(d.RoutingAccessLan),
			AcceptClientRoutes: b(d.RoutingAcceptClientRoutes),
			AcceptServerRoutes: b(d.RoutingAcceptServerRoutes),
		},
		PostQuantum: netbird.SettingsPostQuantum{EnableRosenpass: b(d.RosenpassEnabled), RosenpassPermissive: b(d.RosenpassPermissive)},
		Syslog:      netbird.SettingsSyslog{LogLevel: api.SelectedMap(d.LogLevel.ValueString())},
	}, nil
}

func convertSettingsStructToSchema(d *netbird.Settings) (*settingsResourceModel, error) {
	b := func(s string) types.Bool { return types.BoolValue(tools.StringToBool(s)) }
	return &settingsResourceModel{
		Enabled:                   b(d.General.Enable),
		WireguardPort:             types.Int64Value(tools.StringToInt64(d.General.WireguardPort)),
		IPMapping:                 types.StringValue(d.General.IPMapping),
		FirewallEnabled:           b(d.Firewall.AllowConfig),
		FirewallBlockInbound:      b(d.Firewall.BlockInboundConnection),
		SSHEnabled:                b(d.SSH.Enable),
		SSHRootLogin:              b(d.SSH.EnableRoot),
		SSHSFTP:                   b(d.SSH.EnableSFTP),
		SSHLocalPortForwarding:    b(d.SSH.EnableLocalPortForwarding),
		SSHRemotePortForwarding:   b(d.SSH.EnableRemotePortForwarding),
		SSHAuth:                   b(d.SSH.EnableAuth),
		DNSEnabled:                b(d.DNS.Enable),
		RoutingAccessLan:          b(d.Routing.AccessLan),
		RoutingAcceptClientRoutes: b(d.Routing.AcceptClientRoutes),
		RoutingAcceptServerRoutes: b(d.Routing.AcceptServerRoutes),
		RosenpassEnabled:          b(d.PostQuantum.EnableRosenpass),
		RosenpassPermissive:       b(d.PostQuantum.RosenpassPermissive),
		LogLevel:                  types.StringValue(d.Syslog.LogLevel.String()),
		Id:                        types.StringValue(settingsID),
	}, nil
}

// settingsDefinition is opnsense_netbird_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[netbird.Settings, settingsResourceModel]{
	ServiceName: "netbird",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*netbird.Settings, error) {
		result, err := c.Netbird().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Settings, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *netbird.Settings) error {
		res, err := c.Netbird().SettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the NetBird settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Netbird().Client().ReconfigureService(ctx, "/netbird/service/reconfigure")
	},
}
