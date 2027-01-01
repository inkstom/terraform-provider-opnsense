package ipsec

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "ipsec_settings"

type settingsResourceModel struct {
	Enabled             types.Bool   `tfsdk:"enabled"`
	PreferOldSa         types.Bool   `tfsdk:"prefer_old_sa"`
	DisableVpnRules     types.Bool   `tfsdk:"disable_vpn_rules"`
	PassthroughNetworks types.Set    `tfsdk:"passthrough_networks"`
	UserSources         types.Set    `tfsdk:"user_sources"`
	LocalGroup          types.String `tfsdk:"local_group"`

	Charon    *settingsCharonModel    `tfsdk:"charon"`
	Syslog    *settingsSyslogModel    `tfsdk:"syslog"`
	Attr      *settingsAttrModel      `tfsdk:"attr"`
	EAPRadius *settingsEAPRadiusModel `tfsdk:"eap_radius"`
	XauthPAM  *settingsXauthPAMModel  `tfsdk:"xauth_pam"`

	Id types.String `tfsdk:"id"`
}

type settingsCharonModel struct {
	MaxIKEv1Exchanges     types.Int64   `tfsdk:"max_ikev1_exchanges"`
	Threads               types.Int64   `tfsdk:"threads"`
	IKESATableSize        types.Int64   `tfsdk:"ikesa_table_size"`
	IKESATableSegments    types.Int64   `tfsdk:"ikesa_table_segments"`
	InitLimitHalfOpen     types.Int64   `tfsdk:"init_limit_half_open"`
	IgnoreAcquireTS       types.Bool    `tfsdk:"ignore_acquire_ts"`
	MakeBeforeBreak       types.Bool    `tfsdk:"make_before_break"`
	InstallRoutes         types.Bool    `tfsdk:"install_routes"`
	CiscoUnity            types.Bool    `tfsdk:"cisco_unity"`
	ReqIDBase             types.Int64   `tfsdk:"reqid_base"`
	RetryInitiateInterval types.Int64   `tfsdk:"retry_initiate_interval"`
	RetransmitTries       types.Int64   `tfsdk:"retransmit_tries"`
	RetransmitTimeout     types.Float64 `tfsdk:"retransmit_timeout"`
	RetransmitBase        types.Float64 `tfsdk:"retransmit_base"`
	RetransmitJitter      types.Int64   `tfsdk:"retransmit_jitter"`
	RetransmitLimit       types.Int64   `tfsdk:"retransmit_limit"`
}

type settingsSyslogModel struct {
	IKEName  types.Bool                `tfsdk:"ike_name"`
	LogLevel types.Bool                `tfsdk:"log_level"`
	Levels   *settingsSyslogLevelModel `tfsdk:"levels"`
}

type settingsSyslogLevelModel struct {
	App types.Int64 `tfsdk:"app"`
	Asn types.Int64 `tfsdk:"asn"`
	Cfg types.Int64 `tfsdk:"cfg"`
	Chd types.Int64 `tfsdk:"chd"`
	Dmn types.Int64 `tfsdk:"dmn"`
	Enc types.Int64 `tfsdk:"enc"`
	Esp types.Int64 `tfsdk:"esp"`
	Ike types.Int64 `tfsdk:"ike"`
	Imc types.Int64 `tfsdk:"imc"`
	Imv types.Int64 `tfsdk:"imv"`
	Job types.Int64 `tfsdk:"job"`
	Knl types.Int64 `tfsdk:"knl"`
	Lib types.Int64 `tfsdk:"lib"`
	Mgr types.Int64 `tfsdk:"mgr"`
	Net types.Int64 `tfsdk:"net"`
	Pts types.Int64 `tfsdk:"pts"`
	Tls types.Int64 `tfsdk:"tls"`
	Tnc types.Int64 `tfsdk:"tnc"`
}

type settingsAttrModel struct {
	Subnet        types.Set    `tfsdk:"subnet"`
	SplitInclude  types.Set    `tfsdk:"split_include"`
	DefaultSearch types.String `tfsdk:"default_search"`
	SplitDNSName  types.String `tfsdk:"split_dns_name"`
	LoginBanner   types.String `tfsdk:"login_banner"`
	SavePassword  types.Bool   `tfsdk:"save_password"`
	PFSGroup      types.Int64  `tfsdk:"pfs_group"`
	DNS           types.Set    `tfsdk:"dns"`
	NBNS          types.Set    `tfsdk:"nbns"`
}

type settingsEAPRadiusModel struct {
	Servers    types.Set  `tfsdk:"servers"`
	Accounting types.Bool `tfsdk:"accounting"`
	ClassGroup types.Bool `tfsdk:"class_group"`
}

type settingsXauthPAMModel struct {
	PAMService types.String `tfsdk:"pam_service"`
	Session    types.Bool   `tfsdk:"session"`
	TrimEmail  types.Bool   `tfsdk:"trim_email"`
}

func settingsResourceSchema() schema.Schema {
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepSet := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + " Unset keeps the current value.", ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}}
	}
	keepString := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
	}
	keepInt := func(desc string, v ...validator.Int64) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true, Validators: v,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
	}
	// For numbers OPNsense may leave empty (strongSwan's default), -1 means empty.
	keepEmptyInt := func(desc string) schema.Int64Attribute {
		return keepInt(desc+" `-1` leaves it empty (strongSwan default).", int64validator.AtLeast(-1))
	}
	keepEmptyFloat := func(desc string) schema.Float64Attribute {
		return schema.Float64Attribute{MarkdownDescription: desc + " `-1` leaves it empty (strongSwan default). Unset keeps the current value.",
			Optional: true, Computed: true, PlanModifiers: []planmodifier.Float64{float64planmodifier.UseStateForUnknown()}}
	}
	keepObject := func(desc string, attrs map[string]schema.Attribute) schema.SingleNestedAttribute {
		return schema.SingleNestedAttribute{MarkdownDescription: desc + " Unset keeps the current values.", Optional: true, Computed: true,
			Attributes: attrs, PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()}}
	}
	logLevel := func(desc string) schema.Int64Attribute { return keepInt(desc+".", int64validator.Between(-1, 4)) }

	return schema.Schema{
		MarkdownDescription: "IPsec advanced settings (VPN > IPsec > Advanced Settings). " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",

		Attributes: map[string]schema.Attribute{
			"enabled":              keepBool("Enable IPsec (start strongSwan)."),
			"prefer_old_sa":        keepBool("By default, if several SAs match, the newest one is preferred if it's at least 30 seconds old. Select this option to always prefer old SAs over new ones."),
			"disable_vpn_rules":    keepBool("This option only applies to legacy tunnel configurations, connections do require manual firewall rules being setup."),
			"passthrough_networks": keepSet("This exempts traffic for one or more subnets from getting processed by the IPsec stack in the kernel. When sending all traffic to the remote location, you probably want to add your LAN network(s) here."),
			"user_sources":         keepSet("Select authentication methods to use, leave empty if no challenge response authentication is needed. Values are authentication server names, e.g. `Local Database`. Deprecated in OPNsense (Xauth)."),
			"local_group": schema.StringAttribute{
				MarkdownDescription: "Restrict access to users in the selected local group. Please be aware that other authentication backends will refuse to authenticate when using this option. Value is the group GID; empty allows all. Deprecated in OPNsense (Xauth). Unset keeps the current value.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"charon": keepObject("strongSwan daemon tuning (Charon tab).", map[string]schema.Attribute{
				"max_ikev1_exchanges":  keepEmptyInt("Maximum number of IKEv1 phase 2 exchanges per IKE_SA to keep state about and track concurrently. When using multiple phase 2 definitions a higher value than the default (3) would be advisable to prevent re-keying issues. Deprecated in OPNsense 26.7."),
				"threads":              keepInt("Number of worker threads. Several of these are reserved for long running tasks in internal modules and plugins. Therefore, make sure you don't set this value too low. OPNsense defaults to `16`.", int64validator.Between(1, 65536)),
				"ikesa_table_size":     keepInt("Size of the IKE SA hash table. OPNsense defaults to `32`.", int64validator.Between(1, 65536)),
				"ikesa_table_segments": keepInt("Number of exclusively locked segments in the hash table. OPNsense defaults to `4`.", int64validator.Between(1, 65536)),
				"init_limit_half_open": keepInt("Limit new connections based on the current number of half open IKE_SAs. OPNsense defaults to `1000`.", int64validator.Between(1, 65536)),
				"ignore_acquire_ts":    keepBool("If this is disabled the traffic selectors from the kernel's acquire events, which are derived from the triggering packet, are prepended to the traffic selectors from the configuration for IKEv2 connection. By enabling this, such specific traffic selectors will be ignored and only the ones in the config will be sent. This always happens for IKEv1 connections as the protocol only supports one set of traffic selectors per CHILD SA. OPNsense defaults to `true`."),
				"make_before_break":    keepBool("Initiate IKEv2 reauthentication with a make-before-break instead of a break-before-make scheme. Make-before-break uses overlapping IKE and CHILD SA during reauthentication by first recreating all new SAs before deleting the old ones. This behavior can be beneficial to avoid connectivity gaps during reauthentication, but requires support for overlapping SAs by the peer. OPNsense defaults to `false`."),
				"install_routes":       keepBool("Install routes into a separate routing table for established IPsec tunnels. If disabled a more efficient lookup for source and next-hop addresses is used."),
				"cisco_unity":          keepBool("Send Cisco Unity vendor ID payload (IKEv1 only). Deprecated in OPNsense 26.7."),
				"reqid_base":           keepEmptyInt("Value of the first reqid to be automatically assigned to a CHILD_SA."),
				"retry_initiate_interval": keepInt("Seconds between retries when the remote address cannot be resolved. 0 disables retries. OPNsense 26.7 and later (defaults to `30`); always null on older releases.",
					int64validator.AtLeast(0)),
				"retransmit_tries":   keepEmptyInt("Retransmission: number of retransmissions to send before giving up."),
				"retransmit_timeout": keepEmptyFloat("Retransmission: timeout in seconds."),
				"retransmit_base":    keepEmptyFloat("Retransmission: base of exponential backoff."),
				"retransmit_jitter":  keepEmptyInt("Retransmission: maximum jitter in percent to apply randomly to calculated retransmission timeout (0 to disable)."),
				"retransmit_limit":   keepEmptyInt("Retransmission: upper limit in seconds for calculated retransmission timeout (0 to disable)."),
			}),
			"syslog": keepObject("strongSwan logging (Syslog tab).", map[string]schema.Attribute{
				"ike_name":  keepBool("Prefix each log entry with the connection name and a unique numerical identifier for each IKE_SA. OPNsense defaults to `true`."),
				"log_level": keepBool("Add the log level of each message after the subsystem (e.g. [IKE2]). OPNsense defaults to `false`."),
				"levels": keepObject("Log level per subsystem: `-1` absolutely silent, `0` very basic auditing logs (e.g. SA up/SA down), `1` generic control flow with errors (default), `2` more detailed debugging control flow, `3` including RAW data dumps in hex, `4` also include sensitive material in dumps, e.g. keys.", map[string]schema.Attribute{
					"app": logLevel("Applications other than daemons"),
					"asn": logLevel("Low-level encoding/decoding (ASN.1, X.509 etc.)"),
					"cfg": logLevel("Configuration management and plugins"),
					"chd": logLevel("CHILD_SA/IPsec SA"),
					"dmn": logLevel("Main daemon setup/cleanup/signal handling"),
					"enc": logLevel("Packet encoding/decoding encryption/decryption operations"),
					"esp": logLevel("Libipsec library messages"),
					"ike": logLevel("IKE_SA/ISAKMP SA"),
					"imc": logLevel("Integrity Measurement Collector"),
					"imv": logLevel("Integrity Measurement Verifier"),
					"job": logLevel("Jobs queuing/processing and thread pool management"),
					"knl": logLevel("IPsec/Networking kernel interface"),
					"lib": logLevel("Libstrongswan library messages"),
					"mgr": logLevel("IKE_SA manager, handling synchronization for IKE_SA access"),
					"net": logLevel("IKE network communication"),
					"pts": logLevel("Platform Trust Service"),
					"tls": logLevel("Libtls library messages"),
					"tnc": logLevel("Trusted Network Connect"),
				}),
			}),
			"attr": keepObject("Attributes handed to remote access clients (strongSwan attr plugin, Attr tab).", map[string]schema.Attribute{
				"subnet":         keepSet("The protected sub-networks that this edge-device protects (in CIDR notation). Usually ignored in deference to local_ts, though macOS clients will use this for routes."),
				"split_include":  keepSet("Cisco Unity: subnets to tunnel (CIDR). The unity plugin provides a connection specific approach to assign this attribute."),
				"default_search": keepString("Cisco Unity: default search domain used when resolving host names via the assigned DNS servers."),
				"split_dns_name": keepString("Cisco Unity: if split tunneling is used clients might not install the assigned DNS servers globally. This space-separated list of domain names allows clients, such as macOS, to selectively query the assigned DNS servers. Seems Mac OS X uses only the first item in the list."),
				"login_banner":   keepString("Cisco Unity: message displayed on certain clients after login."),
				"save_password":  keepBool("Cisco Unity: allow client to save Xauth password in local storage."),
				"pfs_group": keepInt("Cisco Unity: PFS group (DH group number, e.g. `14` for 2048 bits). `-1` leaves it empty.",
					int64validator.OneOf(-1, 1, 2, 5, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 28, 29, 30, 31)),
				"dns":  keepSet("DNS server."),
				"nbns": keepSet("WINS server."),
			}),
			"eap_radius": keepObject("strongSwan eap-radius plugin (eap-radius tab).", map[string]schema.Attribute{
				"servers":     keepSet("RADIUS servers to configure. Values are authentication server names."),
				"accounting":  keepBool("Enable RADIUS accounting."),
				"class_group": keepBool("Group selection (class_group)."),
			}),
			"xauth_pam": keepObject("strongSwan xauth-pam plugin (xauth-pam tab). Deprecated in OPNsense 26.7.", map[string]schema.Attribute{
				"pam_service": keepString("PAM service to use for authentication. OPNsense defaults to `ipsec`."),
				"session":     keepBool("Open/close a PAM session for each active IKE_SA. OPNsense defaults to `false`."),
				"trim_email":  keepBool("If an email address is received as an XAuth username, trim it to just the username part. OPNsense defaults to `true`."),
			}),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func settingsDataSourceSchema() dschema.Schema {
	return tools.DataSourceSchemaFromResource(settingsResourceSchema())
}

// int64OrEmpty sends -1 (and an unknown or null value) as empty.
func int64OrEmpty(v types.Int64) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return tools.Int64ToStringNegative(v.ValueInt64())
}

func float64OrEmpty(v types.Float64) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return tools.Float64ToStringNegative(v.ValueFloat64())
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) *ipsec.SettingsBody {
	body := &ipsec.SettingsBody{General: ipsec.SettingsGeneral{
		Enabled:             tools.BoolToString(d.Enabled.ValueBool()),
		PreferredOldSa:      tools.BoolToString(d.PreferOldSa.ValueBool()),
		DisableVpnRules:     tools.BoolToString(d.DisableVpnRules.ValueBool()),
		PassthroughNetworks: api.SelectedMapList(tools.SetToStringSlice(d.PassthroughNetworks)),
		UserSource:          api.SelectedMapList(tools.SetToStringSlice(d.UserSources)),
		LocalGroup:          api.SelectedMap(d.LocalGroup.ValueString()),
	}}
	// Every section is known once imported; if one is missing, leave charon untouched.
	if d.Charon == nil || d.Syslog == nil || d.Syslog.Levels == nil || d.Attr == nil || d.EAPRadius == nil || d.XauthPAM == nil {
		return body
	}
	c, l, a := d.Charon, d.Syslog.Levels, d.Attr
	level := func(v types.Int64) api.SelectedMap { return api.SelectedMap(tools.Int64ToString(v.ValueInt64())) }
	body.Charon = &ipsec.SettingsCharon{
		MaxIKEv1Exchanges:     int64OrEmpty(c.MaxIKEv1Exchanges),
		Threads:               int64OrEmpty(c.Threads),
		IKESATableSize:        int64OrEmpty(c.IKESATableSize),
		IKESATableSegments:    int64OrEmpty(c.IKESATableSegments),
		InitLimitHalfOpen:     int64OrEmpty(c.InitLimitHalfOpen),
		IgnoreAcquireTS:       tools.BoolToString(c.IgnoreAcquireTS.ValueBool()),
		InstallRoutes:         tools.BoolToString(c.InstallRoutes.ValueBool()),
		CiscoUnity:            tools.BoolToString(c.CiscoUnity.ValueBool()),
		MakeBeforeBreak:       tools.BoolToString(c.MakeBeforeBreak.ValueBool()),
		RetransmitTries:       int64OrEmpty(c.RetransmitTries),
		RetransmitTimeout:     float64OrEmpty(c.RetransmitTimeout),
		RetransmitBase:        float64OrEmpty(c.RetransmitBase),
		RetransmitJitter:      int64OrEmpty(c.RetransmitJitter),
		RetransmitLimit:       int64OrEmpty(c.RetransmitLimit),
		ReqIDBase:             int64OrEmpty(c.ReqIDBase),
		RetryInitiateInterval: int64OrEmpty(c.RetryInitiateInterval), // null before 26.7; the client omits ""
		Syslog: ipsec.SettingsCharonSyslog{Daemon: ipsec.SettingsCharonSyslogDaemon{
			IKEName:  tools.BoolToString(d.Syslog.IKEName.ValueBool()),
			LogLevel: tools.BoolToString(d.Syslog.LogLevel.ValueBool()),
			App:      level(l.App), Asn: level(l.Asn), Cfg: level(l.Cfg), Chd: level(l.Chd), Dmn: level(l.Dmn), Enc: level(l.Enc),
			Esp: level(l.Esp), Ike: level(l.Ike), Imc: level(l.Imc), Imv: level(l.Imv), Job: level(l.Job), Knl: level(l.Knl),
			Lib: level(l.Lib), Mgr: level(l.Mgr), Net: level(l.Net), Pts: level(l.Pts), Tls: level(l.Tls), Tnc: level(l.Tnc),
		}},
		Plugins: ipsec.SettingsCharonPlugins{
			Attr: ipsec.SettingsCharonAttr{
				Subnet:        api.SelectedMapList(tools.SetToStringSlice(a.Subnet)),
				SplitInclude:  api.SelectedMapList(tools.SetToStringSlice(a.SplitInclude)),
				DefaultSearch: a.DefaultSearch.ValueString(),
				SplitDNSName:  a.SplitDNSName.ValueString(),
				LoginBanner:   a.LoginBanner.ValueString(),
				SavePassword:  tools.BoolToString(a.SavePassword.ValueBool()),
				PFSGroup:      api.SelectedMap(int64OrEmpty(a.PFSGroup)),
				DNS:           api.SelectedMapList(tools.SetToStringSlice(a.DNS)),
				NBNS:          api.SelectedMapList(tools.SetToStringSlice(a.NBNS)),
			},
			EAPRadius: ipsec.SettingsCharonEAPRadius{
				Servers:    api.SelectedMapList(tools.SetToStringSlice(d.EAPRadius.Servers)),
				Accounting: tools.BoolToString(d.EAPRadius.Accounting.ValueBool()),
				ClassGroup: tools.BoolToString(d.EAPRadius.ClassGroup.ValueBool()),
			},
			XauthPAM: ipsec.SettingsCharonXauthPAM{
				PAMService: d.XauthPAM.PAMService.ValueString(),
				Session:    tools.BoolToString(d.XauthPAM.Session.ValueBool()),
				TrimEmail:  tools.BoolToString(d.XauthPAM.TrimEmail.ValueBool()),
			},
		},
	}
	return body
}

func convertSettingsStructToSchema(b *ipsec.SettingsBody) *settingsResourceModel {
	d := &b.General
	m := &settingsResourceModel{
		Enabled:             types.BoolValue(tools.StringToBool(d.Enabled)),
		PreferOldSa:         types.BoolValue(tools.StringToBool(d.PreferredOldSa)),
		DisableVpnRules:     types.BoolValue(tools.StringToBool(d.DisableVpnRules)),
		PassthroughNetworks: tools.StringSliceToSet(d.PassthroughNetworks),
		UserSources:         tools.StringSliceToSet(d.UserSource),
		LocalGroup:          types.StringValue(d.LocalGroup.String()),
		Id:                  types.StringValue(settingsID),
	}
	c := b.Charon
	if c == nil {
		return m
	}
	// tools.StringToInt64/StringToFloat64 read an empty value as -1.
	num := func(s string) types.Int64 { return types.Int64Value(tools.StringToInt64(s)) }
	level := func(s api.SelectedMap) types.Int64 { return num(s.String()) }
	sd, a := &c.Syslog.Daemon, &c.Plugins.Attr
	m.Charon = &settingsCharonModel{
		MaxIKEv1Exchanges:     num(c.MaxIKEv1Exchanges),
		Threads:               num(c.Threads),
		IKESATableSize:        num(c.IKESATableSize),
		IKESATableSegments:    num(c.IKESATableSegments),
		InitLimitHalfOpen:     num(c.InitLimitHalfOpen),
		IgnoreAcquireTS:       types.BoolValue(tools.StringToBool(c.IgnoreAcquireTS)),
		MakeBeforeBreak:       types.BoolValue(tools.StringToBool(c.MakeBeforeBreak)),
		InstallRoutes:         types.BoolValue(tools.StringToBool(c.InstallRoutes)),
		CiscoUnity:            types.BoolValue(tools.StringToBool(c.CiscoUnity)),
		ReqIDBase:             num(c.ReqIDBase),
		RetryInitiateInterval: tools.StringToInt64Null(c.RetryInitiateInterval),
		RetransmitTries:       num(c.RetransmitTries),
		RetransmitTimeout:     types.Float64Value(tools.StringToFloat64(c.RetransmitTimeout)),
		RetransmitBase:        types.Float64Value(tools.StringToFloat64(c.RetransmitBase)),
		RetransmitJitter:      num(c.RetransmitJitter),
		RetransmitLimit:       num(c.RetransmitLimit),
	}
	m.Syslog = &settingsSyslogModel{
		IKEName:  types.BoolValue(tools.StringToBool(sd.IKEName)),
		LogLevel: types.BoolValue(tools.StringToBool(sd.LogLevel)),
		Levels: &settingsSyslogLevelModel{
			App: level(sd.App), Asn: level(sd.Asn), Cfg: level(sd.Cfg), Chd: level(sd.Chd), Dmn: level(sd.Dmn), Enc: level(sd.Enc),
			Esp: level(sd.Esp), Ike: level(sd.Ike), Imc: level(sd.Imc), Imv: level(sd.Imv), Job: level(sd.Job), Knl: level(sd.Knl),
			Lib: level(sd.Lib), Mgr: level(sd.Mgr), Net: level(sd.Net), Pts: level(sd.Pts), Tls: level(sd.Tls), Tnc: level(sd.Tnc),
		},
	}
	m.Attr = &settingsAttrModel{
		Subnet:        tools.StringSliceToSet(a.Subnet),
		SplitInclude:  tools.StringSliceToSet(a.SplitInclude),
		DefaultSearch: types.StringValue(a.DefaultSearch),
		SplitDNSName:  types.StringValue(a.SplitDNSName),
		LoginBanner:   types.StringValue(a.LoginBanner),
		SavePassword:  types.BoolValue(tools.StringToBool(a.SavePassword)),
		PFSGroup:      level(a.PFSGroup),
		DNS:           tools.StringSliceToSet(a.DNS),
		NBNS:          tools.StringSliceToSet(a.NBNS),
	}
	m.EAPRadius = &settingsEAPRadiusModel{
		Servers:    tools.StringSliceToSet(c.Plugins.EAPRadius.Servers),
		Accounting: types.BoolValue(tools.StringToBool(c.Plugins.EAPRadius.Accounting)),
		ClassGroup: types.BoolValue(tools.StringToBool(c.Plugins.EAPRadius.ClassGroup)),
	}
	m.XauthPAM = &settingsXauthPAMModel{
		PAMService: types.StringValue(c.Plugins.XauthPAM.PAMService),
		Session:    types.BoolValue(tools.StringToBool(c.Plugins.XauthPAM.Session)),
		TrimEmail:  types.BoolValue(tools.StringToBool(c.Plugins.XauthPAM.TrimEmail)),
	}
	return m
}
