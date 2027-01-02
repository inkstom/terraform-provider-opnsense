package ids

import (
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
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

const settingsID = "ids_settings"

type settingsResourceModel struct {
	Enabled           types.Bool   `tfsdk:"enabled"`
	Mode              types.String `tfsdk:"mode"`
	DivertListeners   types.Int64  `tfsdk:"divert_listeners"`
	Promiscuous       types.Bool   `tfsdk:"promiscuous"`
	Interfaces        types.Set    `tfsdk:"interfaces"`
	HomeNetworks      types.Set    `tfsdk:"home_networks"`
	DefaultPacketSize types.Int64  `tfsdk:"default_packet_size"`
	PatternMatcher    types.String `tfsdk:"pattern_matcher"`
	Syslog            types.Bool   `tfsdk:"syslog"`
	SyslogEve         types.Bool   `tfsdk:"syslog_eve"`
	SyslogVerbosity   types.String `tfsdk:"syslog_verbosity"`
	LogRotate         types.String `tfsdk:"log_rotate"`
	LogSaveCount      types.Int64  `tfsdk:"log_save_count"`
	LogPayload        types.Bool   `tfsdk:"log_payload"`

	DetectProfile           types.String `tfsdk:"detect_profile"`
	DetectToClientGroups    types.Int64  `tfsdk:"detect_toclient_groups"`
	DetectToServerGroups    types.Int64  `tfsdk:"detect_toserver_groups"`
	EveHTTPEnabled          types.Bool   `tfsdk:"eve_http_enabled"`
	EveHTTPExtended         types.Bool   `tfsdk:"eve_http_extended"`
	EveHTTPDumpAllHeaders   types.String `tfsdk:"eve_http_dump_all_headers"`
	EveTLSEnabled           types.Bool   `tfsdk:"eve_tls_enabled"`
	EveTLSExtended          types.Bool   `tfsdk:"eve_tls_extended"`
	EveTLSSessionResumption types.Bool   `tfsdk:"eve_tls_session_resumption"`
	EveTLSCustom            types.Set    `tfsdk:"eve_tls_custom"`
	EveQUICEnabled          types.Bool   `tfsdk:"eve_quic_enabled"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepString := func(desc string, options ...string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			Validators:    []validator.String{stringvalidator.OneOf(options...)}}
	}
	keepInt := func(desc string, v validator.Int64) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			Validators:    []validator.Int64{v}}
	}
	keepSet := func(desc string, validators ...validator.Set) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + " Unset keeps the current value.", ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}, Validators: validators}
	}
	groupsHelp := "If Custom is specified. The detection engine tries to split out separate signatures into groups so that a packet is only inspected " +
		"against signatures that can actually match. As in large rule set this would result in way too many groups and memory usage similar " +
		"groups are merged together. `-1` leaves it empty (Suricata's default, %s)."
	groupsRange := int64validator.Any(int64validator.OneOf(-1), int64validator.Between(0, 65535))

	return schema.Schema{
		MarkdownDescription: "Intrusion detection general settings (Services > Intrusion Detection > Administration > Settings). " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state. The rule update schedule is not managed; " +
			"as in the web UI, applying creates the daily rule update cron job if there is none yet.",
		Attributes: map[string]schema.Attribute{
			"enabled": keepBool("Enable intrusion detection system."),
			"mode": keepString("Choose PCAP live capture mode for inspection only (IDS), Netmap to filter all traffic on the selected interfaces in IPS mode "+
				"and Divert to integrate IPS in firewall rules. One of `pcap`, `netmap`, `divert`.", "pcap", "netmap", "divert"),
			"divert_listeners": keepInt("Specify the number of listeners to initiate, usually this equals the number of CPUs in your system, up to a maximum of 16. "+
				"Used in `divert` mode.", int64validator.Between(1, 16)),
			"promiscuous": keepBool("Enable promiscuous mode, for certain setups (like IPS with vlans), this is required to actually capture data on the physical interface."),
			"interfaces":  keepSet("Select interface(s) to use, e.g. `[\"wan\"]`. When enabling IPS, make sure the (virtual) driver supports this feature."),
			"home_networks": keepSet("Networks to interpret as local, all other addresses are considered external. " +
				"Do not cover a whole address family (e.g. any, 0.0.0.0/0 or ::/0): nothing is left as external, so Suricata refuses to start " +
				"or rules for external networks cannot match."),
			"default_packet_size": keepInt("With this option, you can set the size of the packets on your network. It is possible that bigger packets have to be "+
				"processed sometimes. The engine can still process these bigger packets, but processing it will lower the performance. "+
				"`-1` leaves it empty (Suricata's default).", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(82, 65535))),
			"pattern_matcher": keepString("Select the multi-pattern matcher algorithm to use. One of `\"\"` (default), `ac` (Aho-Corasick), "+
				"`ac-ks` (Aho-Corasick, Ken Steele variant), `hs` (Vectorscan).", "", "ac", "ac-ks", "hs"),
			"syslog": keepBool("Send alerts to system log in fast log format. This will not change the alert logging used by the product itself."),
			"syslog_eve": keepBool("Send alerts in eve format to syslog, using log level info. This will not change the alert logging used by the product itself. " +
				"Drop logs will only be send to the internal logger, due to restrictions in suricata."),
			"syslog_verbosity": keepString("Increase the verbosity of the Suricata application logging by increasing the log level from the default. "+
				"One of `\"\"` (default), `v` (info), `vv` (perf), `vvv` (config), `vvvv` (debug).", "", "v", "vv", "vvv", "vvvv"),
			"log_rotate":     keepString("Rotate alert logs at provided interval. One of `W0D23` (weekly), `D0` (daily).", "W0D23", "D0"),
			"log_save_count": keepInt("Number of logs to keep (1 to 1000).", int64validator.Between(1, 1000)),
			"log_payload":    keepBool("Send package payload to the log for further analyses."),
			"detect_profile": keepString("The detection engine builds internal groups of signatures. The engine allow us to specify the profile to use for them, "+
				"to manage memory on an efficient way keeping a good performance. One of `\"\"` (default, Suricata's `medium`), `low`, `medium`, `high`, `custom`.",
				"", "low", "medium", "high", "custom"),
			"detect_toclient_groups": keepInt(fmt.Sprintf(groupsHelp, "3"), groupsRange),
			"detect_toserver_groups": keepInt(fmt.Sprintf(groupsHelp, "25"), groupsRange),
			"eve_http_enabled":       keepBool("Send HTTP metadata to eve-log for further analyses."),
			"eve_http_extended":      keepBool("Add extended information to eve HTTP logging."),
			"eve_http_dump_all_headers": keepString("Make eve HTTP logging dump all HTTP headers. You may choose to dump headers for requests or responses or both. "+
				"One of `\"\"` (none), `request`, `response`, `both`.", "", "request", "response", "both"),
			"eve_tls_enabled":            keepBool("Send TLS metadata to eve-log for further analyses."),
			"eve_tls_extended":           keepBool("Add extended information to eve TLS logging. For example, SNI field."),
			"eve_tls_session_resumption": keepBool("Output TLS transaction where the session is resumed using a session id."),
			"eve_tls_custom": keepSet("Custom TLS fields to include in eve-log for TLS. (Overrides extended if non-empty). Any of `subject`, `issuer`, "+
				"`session_resumed`, `serial`, `fingerprint`, `sni`, `version`, `not_before`, `not_after`, `certificate`, `chain`, `ja3`, `ja3s`, `ja4`.",
				setvalidator.ValueStringsAre(stringvalidator.OneOf("subject", "issuer", "session_resumed", "serial", "fingerprint", "sni", "version",
					"not_before", "not_after", "certificate", "chain", "ja3", "ja3s", "ja4"))),
			"eve_quic_enabled": keepBool("Send QUIC metadata (version, SNI, user agent and JA4 fingerprint) to eve-log for further analyses. " +
				"OPNsense 26.7.11 and later; older versions ignore it and read it back as `false`."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*ids.SettingsGeneral, error) {
	return &ids.SettingsGeneral{
		Enabled:           tools.BoolToString(d.Enabled.ValueBool()),
		Mode:              api.SelectedMap(d.Mode.ValueString()),
		DivertListeners:   tools.Int64ToString(d.DivertListeners.ValueInt64()),
		Promisc:           tools.BoolToString(d.Promiscuous.ValueBool()),
		Interfaces:        api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
		HomeNet:           api.SelectedMapList(tools.SetToStringSlice(d.HomeNetworks)),
		DefaultPacketSize: tools.Int64ToStringNegative(d.DefaultPacketSize.ValueInt64()),
		MPMAlgo:           api.SelectedMap(d.PatternMatcher.ValueString()),
		Syslog:            tools.BoolToString(d.Syslog.ValueBool()),
		SyslogEve:         tools.BoolToString(d.SyslogEve.ValueBool()),
		Verbosity:         api.SelectedMap(d.SyslogVerbosity.ValueString()),
		AlertLogrotate:    api.SelectedMap(d.LogRotate.ValueString()),
		AlertSaveLogs:     tools.Int64ToString(d.LogSaveCount.ValueInt64()),
		LogPayload:        tools.BoolToString(d.LogPayload.ValueBool()),
		Detect: &ids.SettingsDetect{
			Profile:        api.SelectedMap(d.DetectProfile.ValueString()),
			ToClientGroups: tools.Int64ToStringNegative(d.DetectToClientGroups.ValueInt64()),
			ToServerGroups: tools.Int64ToStringNegative(d.DetectToServerGroups.ValueInt64()),
		},
		EveLog: &ids.SettingsEveLog{
			HTTP: ids.SettingsEveLogHTTP{
				Enable:         tools.BoolToString(d.EveHTTPEnabled.ValueBool()),
				Extended:       tools.BoolToString(d.EveHTTPExtended.ValueBool()),
				DumpAllHeaders: api.SelectedMap(d.EveHTTPDumpAllHeaders.ValueString()),
			},
			TLS: ids.SettingsEveLogTLS{
				Enable:            tools.BoolToString(d.EveTLSEnabled.ValueBool()),
				Extended:          tools.BoolToString(d.EveTLSExtended.ValueBool()),
				SessionResumption: tools.BoolToString(d.EveTLSSessionResumption.ValueBool()),
				Custom:            api.SelectedMapList(tools.SetToStringSlice(d.EveTLSCustom)),
			},
			QUIC: ids.SettingsEveLogQUIC{Enable: tools.BoolToString(d.EveQUICEnabled.ValueBool())},
		},
	}, nil
}

func convertSettingsStructToSchema(d *ids.SettingsGeneral) (*settingsResourceModel, error) {
	detect, eve := d.Detect, d.EveLog
	if detect == nil {
		detect = &ids.SettingsDetect{}
	}
	if eve == nil {
		eve = &ids.SettingsEveLog{}
	}
	return &settingsResourceModel{
		Enabled:           types.BoolValue(tools.StringToBool(d.Enabled)),
		Mode:              types.StringValue(string(d.Mode)),
		DivertListeners:   types.Int64Value(tools.StringToInt64(d.DivertListeners)),
		Promiscuous:       types.BoolValue(tools.StringToBool(d.Promisc)),
		Interfaces:        tools.StringSliceToSet(d.Interfaces),
		HomeNetworks:      tools.StringSliceToSet(d.HomeNet),
		DefaultPacketSize: types.Int64Value(tools.StringToInt64(d.DefaultPacketSize)),
		PatternMatcher:    types.StringValue(string(d.MPMAlgo)),
		Syslog:            types.BoolValue(tools.StringToBool(d.Syslog)),
		SyslogEve:         types.BoolValue(tools.StringToBool(d.SyslogEve)),
		SyslogVerbosity:   types.StringValue(string(d.Verbosity)),
		LogRotate:         types.StringValue(string(d.AlertLogrotate)),
		LogSaveCount:      types.Int64Value(tools.StringToInt64(d.AlertSaveLogs)),
		LogPayload:        types.BoolValue(tools.StringToBool(d.LogPayload)),

		DetectProfile:           types.StringValue(string(detect.Profile)),
		DetectToClientGroups:    types.Int64Value(tools.StringToInt64(detect.ToClientGroups)),
		DetectToServerGroups:    types.Int64Value(tools.StringToInt64(detect.ToServerGroups)),
		EveHTTPEnabled:          types.BoolValue(tools.StringToBool(eve.HTTP.Enable)),
		EveHTTPExtended:         types.BoolValue(tools.StringToBool(eve.HTTP.Extended)),
		EveHTTPDumpAllHeaders:   types.StringValue(string(eve.HTTP.DumpAllHeaders)),
		EveTLSEnabled:           types.BoolValue(tools.StringToBool(eve.TLS.Enable)),
		EveTLSExtended:          types.BoolValue(tools.StringToBool(eve.TLS.Extended)),
		EveTLSSessionResumption: types.BoolValue(tools.StringToBool(eve.TLS.SessionResumption)),
		EveTLSCustom:            tools.StringSliceToSet(eve.TLS.Custom),
		EveQUICEnabled:          types.BoolValue(tools.StringToBool(eve.QUIC.Enable)),
		Id:                      types.StringValue(settingsID),
	}, nil
}
