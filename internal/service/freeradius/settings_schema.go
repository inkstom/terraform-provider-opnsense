package freeradius

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "freeradius_settings"

type settingsResourceModel struct {
	Enabled                   types.Bool   `tfsdk:"enabled"`
	VlanAssignment            types.Bool   `tfsdk:"vlan_assignment"`
	FallbackVlanEnabled       types.Bool   `tfsdk:"fallback_vlan_enabled"`
	FallbackVlanAllRequests   types.Bool   `tfsdk:"fallback_vlan_all_requests"`
	FallbackVlanID            types.Int64  `tfsdk:"fallback_vlan_id"`
	FallbackTunnelPassword    types.String `tfsdk:"fallback_tunnel_password"`
	LDAPEnabled               types.Bool   `tfsdk:"ldap_enabled"`
	ExosAttributes            types.Bool   `tfsdk:"exos_attributes"`
	WisprAttributes           types.Bool   `tfsdk:"wispr_attributes"`
	ChillispotAttributes      types.Bool   `tfsdk:"chillispot_attributes"`
	MikrotikAttributes        types.Bool   `tfsdk:"mikrotik_attributes"`
	SqliteEnabled             types.Bool   `tfsdk:"sqlite_enabled"`
	DailySessionLimit         types.Bool   `tfsdk:"daily_session_limit"`
	LogDestination            types.String `tfsdk:"log_destination"`
	LogAuthenticationRequests types.Bool   `tfsdk:"log_authentication_requests"`
	LogBadPasswords           types.Bool   `tfsdk:"log_bad_passwords"`
	LogGoodPasswords          types.Bool   `tfsdk:"log_good_passwords"`
	DHCPEnabled               types.Bool   `tfsdk:"dhcp_enabled"`
	DHCPListenAddress         types.String `tfsdk:"dhcp_listen_address"`
	MysqlEnabled              types.Bool   `tfsdk:"mysql_enabled"`
	MysqlServer               types.String `tfsdk:"mysql_server"`
	MysqlPort                 types.Int64  `tfsdk:"mysql_port"`
	MysqlUser                 types.String `tfsdk:"mysql_user"`
	MysqlPassword             types.String `tfsdk:"mysql_password"`
	MysqlDatabase             types.String `tfsdk:"mysql_database"`
	FallbackProxy             types.Bool   `tfsdk:"fallback_proxy"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "FreeRADIUS general settings (Services > FreeRADIUS > General). OPNsense returns the passwords in plain text. Requires the `os-freeradius` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"freeradius_settings\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":                     tools.KeepBool("This will activate the FreeRADIUS service."),
			"vlan_assignment":             tools.KeepBool("This allows you to dynamically assign VLANs on your physical switch ports."),
			"fallback_vlan_enabled":       tools.KeepBool("This allows you to define a fallback VLAN-Group-ID. Warning: Setting this option will send an accepted RADIUS reply even if the authentication attempt fails. On OPNsense 26.7 this only applies to MAC address authentication unless `fallback_vlan_all_requests` is set."),
			"fallback_vlan_all_requests":  tools.KeepBool("By default, the fallback VLAN only applies to MAC address authentication requests (Service-Type \"Call Check\", RFC 2865 section 5.6). Enable this to apply the fallback to every request that matches no user, whatever Service-Type it carries. Any failed login is then accepted too, including 802.1X and username/password attempts, and gets the fallback VLAN. Available from OPNsense 26.7 (os-freeradius 1.10.3); older versions ignore it."),
			"fallback_vlan_id":            tools.KeepInt("Define the Fallback VLAN group ID. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 4096))),
			"fallback_tunnel_password":    tools.Sensitive(tools.KeepString("Define the Fallback VLAN Tunnel-Password. Allowed characters are 0-9, a-z, A-Z, and ,._-!$%/()+#=: with up to 128 characters.", stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z._\-!$%/()+#={}:]{0,128}$`), "must be up to 128 characters of 0-9a-zA-Z._-!$%/()+#={}:"))),
			"ldap_enabled":                tools.KeepBool("This allows you to bind to an external LDAP server. Be aware that FreeRADIUS will not start if there is no further configuration."),
			"exos_attributes":             tools.KeepBool("This enables the EXOS VLAN and policy attributes assignment via users tab."),
			"wispr_attributes":            tools.KeepBool("This enables the WISPr attributes assignment via users tab."),
			"chillispot_attributes":       tools.KeepBool("This enables the ChilliSpot attributes assignment via users tab."),
			"mikrotik_attributes":         tools.KeepBool("This enables the Mikrotik attributes assignment via users tab."),
			"sqlite_enabled":              tools.KeepBool("This enables SQLite module and accounting."),
			"daily_session_limit":         tools.KeepBool("This enables the Max-Daily-Session attribute assignment via users tab."),
			"log_destination":             tools.KeepString("Set where to log radius requests, defaults to file. One of `files`, `syslog`.", stringvalidator.OneOf("files", "syslog")),
			"log_authentication_requests": tools.KeepBool("Enable the logging of authentication requests, including MAC addresses."),
			"log_bad_passwords":           tools.KeepBool("Logs password if it is rejected."),
			"log_good_passwords":          tools.KeepBool("Logs password if it is correct."),
			"dhcp_enabled":                tools.KeepBool("This will activate the FreeRADIUS DHCP service."),
			"dhcp_listen_address":         tools.KeepString("Set the IP address to listen on."),
			"mysql_enabled":               tools.KeepBool("This enables remote MySQL support."),
			"mysql_server":                tools.KeepString("Set the IP address of remote MySQL server."),
			"mysql_port":                  tools.KeepInt("Set the port of remote MySQL server.", int64validator.Between(1, 65535)),
			"mysql_user":                  tools.KeepString("Set the user of remote MySQL server."),
			"mysql_password":              tools.Sensitive(tools.KeepString("Set the password of remote MySQL server.")),
			"mysql_database":              tools.KeepString("Set database name of remote MySQL server."),
			"fallback_proxy":              tools.KeepBool("Fallback for proxy server."),
			"id":                          schema.StringAttribute{Computed: true, MarkdownDescription: "Always `freeradius_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*freeradius.General, error) {
	return &freeradius.General{
		Enabled:                  tools.BoolToString(d.Enabled.ValueBool()),
		VlanAssign:               tools.BoolToString(d.VlanAssignment.ValueBool()),
		FallbackVlanEnabled:      tools.BoolToString(d.FallbackVlanEnabled.ValueBool()),
		FallbackVlanAnyService:   tools.BoolToString(d.FallbackVlanAllRequests.ValueBool()),
		FallbackVlanID:           tools.Int64ToStringNegative(d.FallbackVlanID.ValueInt64()),
		FallbackTunnelPassword:   d.FallbackTunnelPassword.ValueString(),
		LdapEnabled:              tools.BoolToString(d.LDAPEnabled.ValueBool()),
		Exos:                     tools.BoolToString(d.ExosAttributes.ValueBool()),
		Wispr:                    tools.BoolToString(d.WisprAttributes.ValueBool()),
		ChilliSpot:               tools.BoolToString(d.ChillispotAttributes.ValueBool()),
		Mikrotik:                 tools.BoolToString(d.MikrotikAttributes.ValueBool()),
		Sqlite:                   tools.BoolToString(d.SqliteEnabled.ValueBool()),
		SessionLimit:             tools.BoolToString(d.DailySessionLimit.ValueBool()),
		LogDestination:           api.SelectedMap(d.LogDestination.ValueString()),
		LogAuthenticationRequest: tools.BoolToString(d.LogAuthenticationRequests.ValueBool()),
		LogAuthBadPass:           tools.BoolToString(d.LogBadPasswords.ValueBool()),
		LogAuthGoodPass:          tools.BoolToString(d.LogGoodPasswords.ValueBool()),
		DhcpEnabled:              tools.BoolToString(d.DHCPEnabled.ValueBool()),
		DhcpListenIP:             d.DHCPListenAddress.ValueString(),
		Mysql:                    tools.BoolToString(d.MysqlEnabled.ValueBool()),
		MysqlServer:              d.MysqlServer.ValueString(),
		MysqlPort:                tools.Int64ToStringNegative(d.MysqlPort.ValueInt64()),
		MysqlUser:                d.MysqlUser.ValueString(),
		MysqlPassword:            d.MysqlPassword.ValueString(),
		MysqlDb:                  d.MysqlDatabase.ValueString(),
		FallbackProxy:            tools.BoolToString(d.FallbackProxy.ValueBool()),
	}, nil
}

func convertSettingsStructToSchema(d *freeradius.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:                   types.BoolValue(tools.StringToBool(d.Enabled)),
		VlanAssignment:            types.BoolValue(tools.StringToBool(d.VlanAssign)),
		FallbackVlanEnabled:       types.BoolValue(tools.StringToBool(d.FallbackVlanEnabled)),
		FallbackVlanAllRequests:   types.BoolValue(tools.StringToBool(d.FallbackVlanAnyService)),
		FallbackVlanID:            types.Int64Value(tools.StringToInt64(d.FallbackVlanID)),
		FallbackTunnelPassword:    types.StringValue(d.FallbackTunnelPassword),
		LDAPEnabled:               types.BoolValue(tools.StringToBool(d.LdapEnabled)),
		ExosAttributes:            types.BoolValue(tools.StringToBool(d.Exos)),
		WisprAttributes:           types.BoolValue(tools.StringToBool(d.Wispr)),
		ChillispotAttributes:      types.BoolValue(tools.StringToBool(d.ChilliSpot)),
		MikrotikAttributes:        types.BoolValue(tools.StringToBool(d.Mikrotik)),
		SqliteEnabled:             types.BoolValue(tools.StringToBool(d.Sqlite)),
		DailySessionLimit:         types.BoolValue(tools.StringToBool(d.SessionLimit)),
		LogDestination:            types.StringValue(string(d.LogDestination)),
		LogAuthenticationRequests: types.BoolValue(tools.StringToBool(d.LogAuthenticationRequest)),
		LogBadPasswords:           types.BoolValue(tools.StringToBool(d.LogAuthBadPass)),
		LogGoodPasswords:          types.BoolValue(tools.StringToBool(d.LogAuthGoodPass)),
		DHCPEnabled:               types.BoolValue(tools.StringToBool(d.DhcpEnabled)),
		DHCPListenAddress:         types.StringValue(d.DhcpListenIP),
		MysqlEnabled:              types.BoolValue(tools.StringToBool(d.Mysql)),
		MysqlServer:               types.StringValue(d.MysqlServer),
		MysqlPort:                 types.Int64Value(tools.StringToInt64(d.MysqlPort)),
		MysqlUser:                 types.StringValue(d.MysqlUser),
		MysqlPassword:             types.StringValue(d.MysqlPassword),
		MysqlDatabase:             types.StringValue(d.MysqlDb),
		FallbackProxy:             types.BoolValue(tools.StringToBool(d.FallbackProxy)),
		Id:                        types.StringValue(settingsID),
	}, nil
}
