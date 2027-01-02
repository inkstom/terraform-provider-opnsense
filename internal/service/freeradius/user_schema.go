package freeradius

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type userResourceModel struct {
	Enabled             types.Bool   `tfsdk:"enabled"`
	Username            types.String `tfsdk:"username"`
	Password            types.String `tfsdk:"password"`
	PasswordEncryption  types.String `tfsdk:"password_encryption"`
	Description         types.String `tfsdk:"description"`
	IPAddress           types.String `tfsdk:"ip_address"`
	SubnetMask          types.String `tfsdk:"subnet_mask"`
	Routes              types.Set    `tfsdk:"routes"`
	IPv6Address         types.String `tfsdk:"ipv6_address"`
	Vlan                types.Int64  `tfsdk:"vlan"`
	LoginTime           types.String `tfsdk:"login_time"`
	SimultaneousUse     types.Int64  `tfsdk:"simultaneous_use"`
	ExosVlanUntagged    types.Int64  `tfsdk:"exos_vlan_untagged"`
	ExosVlanTagged      types.Set    `tfsdk:"exos_vlan_tagged"`
	ExosPolicy          types.String `tfsdk:"exos_policy"`
	WisprBWMinUp        types.Int64  `tfsdk:"wispr_bw_min_up"`
	WisprBWMaxUp        types.Int64  `tfsdk:"wispr_bw_max_up"`
	WisprBWMinDown      types.Int64  `tfsdk:"wispr_bw_min_down"`
	WisprBWMaxDown      types.Int64  `tfsdk:"wispr_bw_max_down"`
	ChillispotBWMaxUp   types.Int64  `tfsdk:"chillispot_bw_max_up"`
	ChillispotBWMaxDown types.Int64  `tfsdk:"chillispot_bw_max_down"`
	MikrotikVlanID      types.Int64  `tfsdk:"mikrotik_vlan_id"`
	MikrotikVlanType    types.Int64  `tfsdk:"mikrotik_vlan_type"`
	MaxDailySession     types.Int64  `tfsdk:"max_daily_session"`
	ServiceTypes        types.Set    `tfsdk:"service_types"`
	Avpairs             types.Set    `tfsdk:"avpairs"`
	TunnelPassword      types.String `tfsdk:"tunnel_password"`

	Id types.String `tfsdk:"id"`
}

func userResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A FreeRADIUS user (Services > FreeRADIUS > Users). OPNsense returns the passwords in plain text. The vendor attributes (`exos_*`, `wispr_*`, `chillispot_*`, `mikrotik_*`, `max_daily_session`) only render while the matching switch in `opnsense_freeradius_settings` is on. Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":                tools.OptBool("This will enable or disable the user account.", true),
			"username":               schema.StringAttribute{MarkdownDescription: "Set the unique username for the user. Allowed characters are 0-9, a-z, A-Z, and ._-@/:.", Required: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z@._\-/:]{1,128}$`), "must be 1 to 128 characters of 0-9a-zA-Z@._-/:")}},
			"password":               schema.StringAttribute{MarkdownDescription: "Set the password for the user. Allowed characters are 0-9, a-z, A-Z, and ,._-!$%/()+#=:& with up to 128 characters.", Required: true, Sensitive: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z._\-!$%/()+#={}:&]{1,128}$`), "must be 1 to 128 characters of 0-9a-zA-Z._-!$%/()+#={}:&")}},
			"password_encryption":    optString("Set encryption or hash for stored password. `Cleartext-Password` stores the password in plaintext and works with all RADIUS authentication protocols. `NT-Password` takes an NT hash of the password (pre-hashed) and works with MS-CHAP and MS-CHAPv2 (PEAP), but not with EAP-TTLS/PAP. One of `Cleartext-Password`, `NT-Password`.", "Cleartext-Password", stringvalidator.OneOf("Cleartext-Password", "NT-Password")),
			"description":            optString("Given name, last name, or anything you need to describe.", ""),
			"ip_address":             optString("Set the IP address the user should receive.", ""),
			"subnet_mask":            optString("Subnet to receive, e.g. 255.255.255.0.", ""),
			"routes":                 optSet("Routes in CIDR notation, e.g. 192.168.2.0/24."),
			"ipv6_address":           optString("Set the IPv6 address the user should receive.", ""),
			"vlan":                   optInt("VLAN ID the user receives, e.g. for 802.1X. Leave empty if you don't know what it is. `-1` leaves it empty.", -1, int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 4096))),
			"login_time":             optString("With this option you can set a time frame how long the user is allowed to be logged in.", ""),
			"simultaneous_use":       optInt("Set how many times one account is allowed to login at the same time. `-1` leaves it empty.", -1, int64validator.Any(int64validator.OneOf(-1), int64validator.Between(0, 1024))),
			"exos_vlan_untagged":     optInt("Set exos vlan untagged. `-1` leaves it empty.", -1),
			"exos_vlan_tagged":       optSet("Set the EXOS tagged VLAN IDs."),
			"exos_policy":            optString("Set exos policy filter id with Filter-ID=\"Entrasys:version=1:mgmt=su:policy=[policy_name]\".", ""),
			"wispr_bw_min_up":        optInt("Set the minimum upload bandwidth for WISPr attribute. The value is treated as bits/s. `-1` leaves it empty.", -1),
			"wispr_bw_max_up":        optInt("Set the maximum upload bandwidth for WISPr attribute. The value is treated as bits/s. `-1` leaves it empty.", -1),
			"wispr_bw_min_down":      optInt("Set the minimum download bandwidth for WISPr attribute. The value is treated as bits/s. `-1` leaves it empty.", -1),
			"wispr_bw_max_down":      optInt("Set the maximum download bandwidth for WISPr attribute. The value is treated as bits/s. `-1` leaves it empty.", -1),
			"chillispot_bw_max_up":   optInt("Set the maximum upload bandwidth for ChilliSpot attribute. The value is treated as kbits/s. `-1` leaves it empty.", -1),
			"chillispot_bw_max_down": optInt("Set the maximum download bandwidth for ChilliSpot attribute. The value is treated as kbits/s. `-1` leaves it empty.", -1),
			"mikrotik_vlan_id":       optInt("Set the Mikrotik VLAN ID attribute. Mikrotik uses own attributes for VLAN assignment. `-1` leaves it empty.", -1),
			"mikrotik_vlan_type":     optInt("Set the Mikrotik VLAN type attribute. For general use a value of 0 is fine. `-1` leaves it empty.", -1),
			"max_daily_session":      optInt("Set the maximum session limit in seconds. This can be used by the Captive Portal. `-1` leaves it empty.", -1),
			"service_types":          optSet("Set the Service-Type attributes for this user (RFC 2865 numbers).", setvalidator.ValueStringsAre(stringvalidator.OneOf("1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19"))),
			"avpairs":                optSet("UUIDs of the `opnsense_freeradius_avpair` entries to send for this user."),
			"tunnel_password":        tools.Sensitive(optString("Set the Tunnel-Password attribute for the user. Allowed characters are 0-9, a-z, A-Z, and ,._-!$%/()+#=: with up to 128 characters.", "", stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z._\-!$%/()+#={}:]{0,128}$`), "must be up to 128 characters of 0-9a-zA-Z._-!$%/()+#={}:"))),
			"id":                     schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the user.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertUserSchemaToStruct(d *userResourceModel) (*freeradius.User, error) {
	return &freeradius.User{
		Enabled:                     tools.BoolToString(d.Enabled.ValueBool()),
		Username:                    d.Username.ValueString(),
		Password:                    d.Password.ValueString(),
		PasswordEncryption:          api.SelectedMap(d.PasswordEncryption.ValueString()),
		Description:                 d.Description.ValueString(),
		IP:                          d.IPAddress.ValueString(),
		Subnet:                      d.SubnetMask.ValueString(),
		Route:                       api.SelectedMapList(tools.SetToStringSlice(d.Routes)),
		IP6:                         d.IPv6Address.ValueString(),
		Vlan:                        tools.Int64ToStringNegative(d.Vlan.ValueInt64()),
		LoginTime:                   d.LoginTime.ValueString(),
		SimUse:                      tools.Int64ToStringNegative(d.SimultaneousUse.ValueInt64()),
		ExosVlanUntagged:            tools.Int64ToStringNegative(d.ExosVlanUntagged.ValueInt64()),
		ExosVlanTagged:              api.SelectedMapList(tools.SetToStringSlice(d.ExosVlanTagged)),
		ExosPolicy:                  d.ExosPolicy.ValueString(),
		WisprBWMinUp:                tools.Int64ToStringNegative(d.WisprBWMinUp.ValueInt64()),
		WisprBWMaxUp:                tools.Int64ToStringNegative(d.WisprBWMaxUp.ValueInt64()),
		WisprBWMinDown:              tools.Int64ToStringNegative(d.WisprBWMinDown.ValueInt64()),
		WisprBWMaxDown:              tools.Int64ToStringNegative(d.WisprBWMaxDown.ValueInt64()),
		ChilliSpotBWMaxUp:           tools.Int64ToStringNegative(d.ChillispotBWMaxUp.ValueInt64()),
		ChilliSpotBWMaxDown:         tools.Int64ToStringNegative(d.ChillispotBWMaxDown.ValueInt64()),
		MikrotikVlanIDNumber:        tools.Int64ToStringNegative(d.MikrotikVlanID.ValueInt64()),
		MikrotikVlanIDType:          tools.Int64ToStringNegative(d.MikrotikVlanType.ValueInt64()),
		SessionLimitMaxSessionLimit: tools.Int64ToStringNegative(d.MaxDailySession.ValueInt64()),
		ServiceType:                 api.SelectedMapList(tools.SetToStringSlice(d.ServiceTypes)),
		LinkedAvpair:                api.SelectedMapList(tools.SetToStringSlice(d.Avpairs)),
		TunnelPassword:              d.TunnelPassword.ValueString(),
	}, nil
}

func convertUserStructToSchema(d *freeradius.User) (*userResourceModel, error) {
	return &userResourceModel{
		Enabled:             types.BoolValue(tools.StringToBool(d.Enabled)),
		Username:            types.StringValue(d.Username),
		Password:            types.StringValue(d.Password),
		PasswordEncryption:  types.StringValue(string(d.PasswordEncryption)),
		Description:         types.StringValue(d.Description),
		IPAddress:           types.StringValue(d.IP),
		SubnetMask:          types.StringValue(d.Subnet),
		Routes:              tools.StringSliceToSet(d.Route),
		IPv6Address:         types.StringValue(d.IP6),
		Vlan:                types.Int64Value(tools.StringToInt64(d.Vlan)),
		LoginTime:           types.StringValue(d.LoginTime),
		SimultaneousUse:     types.Int64Value(tools.StringToInt64(d.SimUse)),
		ExosVlanUntagged:    types.Int64Value(tools.StringToInt64(d.ExosVlanUntagged)),
		ExosVlanTagged:      tools.StringSliceToSet(d.ExosVlanTagged),
		ExosPolicy:          types.StringValue(d.ExosPolicy),
		WisprBWMinUp:        types.Int64Value(tools.StringToInt64(d.WisprBWMinUp)),
		WisprBWMaxUp:        types.Int64Value(tools.StringToInt64(d.WisprBWMaxUp)),
		WisprBWMinDown:      types.Int64Value(tools.StringToInt64(d.WisprBWMinDown)),
		WisprBWMaxDown:      types.Int64Value(tools.StringToInt64(d.WisprBWMaxDown)),
		ChillispotBWMaxUp:   types.Int64Value(tools.StringToInt64(d.ChilliSpotBWMaxUp)),
		ChillispotBWMaxDown: types.Int64Value(tools.StringToInt64(d.ChilliSpotBWMaxDown)),
		MikrotikVlanID:      types.Int64Value(tools.StringToInt64(d.MikrotikVlanIDNumber)),
		MikrotikVlanType:    types.Int64Value(tools.StringToInt64(d.MikrotikVlanIDType)),
		MaxDailySession:     types.Int64Value(tools.StringToInt64(d.SessionLimitMaxSessionLimit)),
		ServiceTypes:        tools.StringSliceToSet(d.ServiceType),
		Avpairs:             tools.StringSliceToSet(d.LinkedAvpair),
		TunnelPassword:      types.StringValue(d.TunnelPassword),
	}, nil
}
