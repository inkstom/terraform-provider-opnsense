package nut

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nut"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "nut_settings"

var upsNameRegex = regexp.MustCompile(`^[0-9a-zA-Z._\-]{1,128}$`)

type settingsResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Mode    types.String `tfsdk:"mode"`
	Name    types.String `tfsdk:"name"`
	Listen  types.Set    `tfsdk:"listen"`

	AdminPassword   types.String `tfsdk:"admin_password"`
	MonitorPassword types.String `tfsdk:"monitor_password"`

	UsbhidEnabled    types.Bool `tfsdk:"usbhid_enabled"`
	UsbhidArgs       types.Set  `tfsdk:"usbhid_args"`
	ApcsmartEnabled  types.Bool `tfsdk:"apcsmart_enabled"`
	ApcsmartArgs     types.Set  `tfsdk:"apcsmart_args"`
	BcmxcpusbEnabled types.Bool `tfsdk:"bcmxcpusb_enabled"`
	BcmxcpusbArgs    types.Set  `tfsdk:"bcmxcpusb_args"`
	BlazerusbEnabled types.Bool `tfsdk:"blazerusb_enabled"`
	BlazerusbArgs    types.Set  `tfsdk:"blazerusb_args"`
	BlazerserEnabled types.Bool `tfsdk:"blazerser_enabled"`
	BlazerserArgs    types.Set  `tfsdk:"blazerser_args"`
	QxEnabled        types.Bool `tfsdk:"qx_enabled"`
	QxArgs           types.Set  `tfsdk:"qx_args"`
	RielloEnabled    types.Bool `tfsdk:"riello_enabled"`
	RielloArgs       types.Set  `tfsdk:"riello_args"`
	SnmpEnabled      types.Bool `tfsdk:"snmp_enabled"`
	SnmpArgs         types.Set  `tfsdk:"snmp_args"`

	ApcupsdEnabled  types.Bool   `tfsdk:"apcupsd_enabled"`
	ApcupsdHostname types.String `tfsdk:"apcupsd_hostname"`
	ApcupsdPort     types.Int64  `tfsdk:"apcupsd_port"`

	NetclientEnabled  types.Bool   `tfsdk:"netclient_enabled"`
	NetclientAddress  types.String `tfsdk:"netclient_address"`
	NetclientPort     types.Int64  `tfsdk:"netclient_port"`
	NetclientUser     types.String `tfsdk:"netclient_user"`
	NetclientPassword types.String `tfsdk:"netclient_password"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	const keep = " Unset keeps the current value."
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepString := func(desc string, v ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: v}
	}
	keepPort := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + " `-1` leaves it empty." + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			Validators:    []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 65535))}}
	}
	keepSet := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + keep, ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}}
	}
	secret := func(desc string) schema.StringAttribute {
		a := keepString(desc + " OPNsense stores it in plain text and returns it from the API.")
		a.Sensitive = true
		return a
	}

	return schema.Schema{
		MarkdownDescription: "Network UPS Tools settings (Services > Nut > Configuration). Requires the `os-nut` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled": keepBool("Enable or disable the nut service. If enabled, the system will shutdown when the UPS emits a low battery warning. OPNsense defaults to `false`."),
			"mode":    keepString("Set the service mode: `standalone` or `netclient`. OPNsense defaults to `standalone`.", stringvalidator.OneOf("standalone", "netclient")),
			"name":    keepString("Set a name for your UPS. Letters, digits, `.`, `_` and `-`. OPNsense defaults to `UPSName`.", stringvalidator.RegexMatches(upsNameRegex, "must be 1 to 128 letters, digits, dots, underscores or dashes")),
			"listen":  keepSet("Set the addresses this service listen on. OPNsense defaults to `[\"127.0.0.1\", \"::1\"]`."),

			"admin_password":   secret("Set the password for admin user \"admin\". OPNsense defaults to `Password`."),
			"monitor_password": secret("Set the password for monitoring user \"monuser\". OPNsense defaults to `Password`."),

			"usbhid_enabled":    keepBool("Enable the USBHID driver. OPNsense defaults to `false`."),
			"usbhid_args":       keepSet("Set extra arguments for this UPS, e.g. `port=auto`. OPNsense defaults to `[\"port=auto\"]`."),
			"apcsmart_enabled":  keepBool("Enable the APCSMART driver. OPNsense defaults to `false`."),
			"apcsmart_args":     keepSet("Set extra arguments for this UPS, e.g. `port=auto`. OPNsense defaults to `[\"port=auto\"]`."),
			"bcmxcpusb_enabled": keepBool("Enable the PowerWare BCMXCPUSB driver. OPNsense defaults to `false`."),
			"bcmxcpusb_args":    keepSet("Set extra arguments for this UPS, e.g. `port=auto`. OPNsense defaults to `[\"port=auto\"]`."),
			"blazerusb_enabled": keepBool("Enable the BlazerUSB driver. OPNsense defaults to `false`."),
			"blazerusb_args":    keepSet("Set extra arguments for this UPS, e.g. `port=auto`. OPNsense defaults to `[\"port=auto\"]`."),
			"blazerser_enabled": keepBool("Enable the BlazerSerial driver. Please be aware that this driver needs to run nut-tools as root. OPNsense defaults to `false`."),
			"blazerser_args":    keepSet("Set extra arguments for this UPS, e.g. `port=auto`. OPNsense defaults to `[\"port=auto\"]`."),
			"qx_enabled":        keepBool("Enable the QX driver. OPNsense defaults to `false`."),
			"qx_args":           keepSet("Set extra arguments for this UPS, e.g. `port=auto`. OPNsense defaults to `[\"port=auto\"]`."),
			"riello_enabled":    keepBool("Enable the Riello driver. OPNsense defaults to `false`."),
			"riello_args":       keepSet("Set extra arguments for this UPS, e.g. `port=auto`. OPNsense defaults to `[\"port=auto\"]`."),
			"snmp_enabled":      keepBool("Enable the SNMP driver. OPNsense defaults to `false`."),
			"snmp_args":         keepSet("Set extra arguments for this UPS, e.g. `community=public`. OPNsense defaults to `[\"community=public\"]`."),

			"apcupsd_enabled":  keepBool("Enable the APCUPSD controlled devices driver. OPNsense defaults to `false`."),
			"apcupsd_hostname": keepString("Set the hostname or ip of the remote apcupsd server. OPNsense defaults to `localhost`."),
			"apcupsd_port":     keepPort("Set the port of the remote apcupsd server (optional)."),

			"netclient_enabled":  keepBool("Enable the Netclient driver. OPNsense defaults to `false`."),
			"netclient_address":  keepString("Set the IP address of the remote NUT server. `\"\"` clears it."),
			"netclient_port":     keepPort("Set the TCP port of the remote NUT server. OPNsense defaults to `3493`."),
			"netclient_user":     keepString("Set the username of the remote NUT server. `\"\"` clears it."),
			"netclient_password": secret("Set the password of the remote NUT server. `\"\"` clears it."),

			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func driver(enabled types.Bool, args types.Set) nut.SettingsDriver {
	return nut.SettingsDriver{Enable: tools.BoolToString(enabled.ValueBool()), Args: api.SelectedMapList(tools.SetToStringSlice(args))}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*nut.Settings, error) {
	return &nut.Settings{
		General: nut.SettingsGeneral{
			Enable: tools.BoolToString(d.Enabled.ValueBool()),
			Mode:   api.SelectedMap(d.Mode.ValueString()),
			Name:   d.Name.ValueString(),
			Listen: api.SelectedMapList(tools.SetToStringSlice(d.Listen)),
		},
		Account: nut.SettingsAccount{
			AdminPassword: d.AdminPassword.ValueString(),
			MonPassword:   d.MonitorPassword.ValueString(),
		},
		Usbhid:    driver(d.UsbhidEnabled, d.UsbhidArgs),
		Apcsmart:  driver(d.ApcsmartEnabled, d.ApcsmartArgs),
		Bcmxcpusb: driver(d.BcmxcpusbEnabled, d.BcmxcpusbArgs),
		Blazerusb: driver(d.BlazerusbEnabled, d.BlazerusbArgs),
		Blazerser: driver(d.BlazerserEnabled, d.BlazerserArgs),
		Qx:        driver(d.QxEnabled, d.QxArgs),
		Riello:    driver(d.RielloEnabled, d.RielloArgs),
		Snmp:      driver(d.SnmpEnabled, d.SnmpArgs),
		Apcupsd: nut.SettingsApcupsd{
			Enable:   tools.BoolToString(d.ApcupsdEnabled.ValueBool()),
			Hostname: d.ApcupsdHostname.ValueString(),
			Port:     tools.Int64ToStringNegative(d.ApcupsdPort.ValueInt64()),
		},
		Netclient: nut.SettingsNetclient{
			Enable:   tools.BoolToString(d.NetclientEnabled.ValueBool()),
			Address:  d.NetclientAddress.ValueString(),
			Port:     tools.Int64ToStringNegative(d.NetclientPort.ValueInt64()),
			User:     d.NetclientUser.ValueString(),
			Password: d.NetclientPassword.ValueString(),
		},
	}, nil
}

func convertSettingsStructToSchema(d *nut.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:           types.BoolValue(tools.StringToBool(d.General.Enable)),
		Mode:              types.StringValue(string(d.General.Mode)),
		Name:              types.StringValue(d.General.Name),
		Listen:            tools.StringSliceToSet(d.General.Listen),
		AdminPassword:     types.StringValue(d.Account.AdminPassword),
		MonitorPassword:   types.StringValue(d.Account.MonPassword),
		UsbhidEnabled:     types.BoolValue(tools.StringToBool(d.Usbhid.Enable)),
		UsbhidArgs:        tools.StringSliceToSet(d.Usbhid.Args),
		ApcsmartEnabled:   types.BoolValue(tools.StringToBool(d.Apcsmart.Enable)),
		ApcsmartArgs:      tools.StringSliceToSet(d.Apcsmart.Args),
		BcmxcpusbEnabled:  types.BoolValue(tools.StringToBool(d.Bcmxcpusb.Enable)),
		BcmxcpusbArgs:     tools.StringSliceToSet(d.Bcmxcpusb.Args),
		BlazerusbEnabled:  types.BoolValue(tools.StringToBool(d.Blazerusb.Enable)),
		BlazerusbArgs:     tools.StringSliceToSet(d.Blazerusb.Args),
		BlazerserEnabled:  types.BoolValue(tools.StringToBool(d.Blazerser.Enable)),
		BlazerserArgs:     tools.StringSliceToSet(d.Blazerser.Args),
		QxEnabled:         types.BoolValue(tools.StringToBool(d.Qx.Enable)),
		QxArgs:            tools.StringSliceToSet(d.Qx.Args),
		RielloEnabled:     types.BoolValue(tools.StringToBool(d.Riello.Enable)),
		RielloArgs:        tools.StringSliceToSet(d.Riello.Args),
		SnmpEnabled:       types.BoolValue(tools.StringToBool(d.Snmp.Enable)),
		SnmpArgs:          tools.StringSliceToSet(d.Snmp.Args),
		ApcupsdEnabled:    types.BoolValue(tools.StringToBool(d.Apcupsd.Enable)),
		ApcupsdHostname:   types.StringValue(d.Apcupsd.Hostname),
		ApcupsdPort:       types.Int64Value(tools.StringToInt64(d.Apcupsd.Port)),
		NetclientEnabled:  types.BoolValue(tools.StringToBool(d.Netclient.Enable)),
		NetclientAddress:  types.StringValue(d.Netclient.Address),
		NetclientPort:     types.Int64Value(tools.StringToInt64(d.Netclient.Port)),
		NetclientUser:     types.StringValue(d.Netclient.User),
		NetclientPassword: types.StringValue(d.Netclient.Password),
		Id:                types.StringValue(settingsID),
	}, nil
}
