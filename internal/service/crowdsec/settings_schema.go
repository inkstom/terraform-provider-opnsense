package crowdsec

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/crowdsec"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "crowdsec_settings"

type settingsResourceModel struct {
	AgentEnabled            types.Bool   `tfsdk:"agent_enabled"`
	LapiEnabled             types.Bool   `tfsdk:"lapi_enabled"`
	FirewallBouncerEnabled  types.Bool   `tfsdk:"firewall_bouncer_enabled"`
	EnrollKey               types.String `tfsdk:"enroll_key"`
	LapiManualConfiguration types.Bool   `tfsdk:"lapi_manual_configuration"`
	LapiListenAddress       types.String `tfsdk:"lapi_listen_address"`
	LapiListenPort          types.Int64  `tfsdk:"lapi_listen_port"`
	RulesEnabled            types.Bool   `tfsdk:"rules_enabled"`
	RulesLog                types.Bool   `tfsdk:"rules_log"`
	RulesTag                types.String `tfsdk:"rules_tag"`
	FirewallBouncerVerbose  types.Bool   `tfsdk:"firewall_bouncer_verbose"`

	Id types.String `tfsdk:"id"`
}

var alnum63 = regexp.MustCompile(`^[0-9a-zA-Z]{1,63}$`)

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
	alnum := func(what string) validator.String {
		return stringvalidator.Any(stringvalidator.OneOf(""), stringvalidator.RegexMatches(alnum63, what+" must be 1 to 63 letters or digits"))
	}
	enrollKey := keepString("Enrollment key from https://app.crowdsec.net: click \"Enroll command\" on the website and copy the key here. `\"\"` clears it.", alnum("the enrollment key"))
	enrollKey.Sensitive = true

	return schema.Schema{
		MarkdownDescription: "CrowdSec settings (Services > CrowdSec > Settings). Requires the `os-crowdsec` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state. The log processor and LAPI talk to the CrowdSec central API once enabled, " +
			"and the remediation component with `rules_enabled` loads block rules on every interface.",
		Attributes: map[string]schema.Attribute{
			"agent_enabled":            keepBool("Enable/disable the CrowdSec agent (log processor, IDS). Keep this enabled to detect attacks and receive alerts from the CrowdSec central service. OPNsense defaults to `true`."),
			"lapi_enabled":             keepBool("Enable/disable the CrowdSec Local API. Keep this enabled unless you connect to a LAPI on another machine. OPNsense defaults to `true`."),
			"firewall_bouncer_enabled": keepBool("Enable/disable the remediation component (IPS). Keep this enabled to block packets from the attacking IP addresses. OPNsense defaults to `true`."),
			"enroll_key":               enrollKey,
			"lapi_manual_configuration": keepBool("Avoid overwriting LAPI settings for config.yaml, local_api_credentials.yaml, crowdsec-firewall-bouncer.yaml. " +
				"`lapi_listen_address` and `lapi_listen_port` will be ignored. Allows unsupported configurations like linking together multiple opnsense instances " +
				"or connecting to an existing crowdsec multi-server setup. OPNsense defaults to `false`."),
			"lapi_listen_address": keepString("Where to listen for LAPI connections: IP address. You can change it to a LAN address to connect from other agents/machines and bouncers. OPNsense defaults to `127.0.0.1`."),
			"lapi_listen_port": schema.Int64Attribute{
				MarkdownDescription: "Where to listen for LAPI connections: port. You can change it to avoid conflicts with existing services. OPNsense defaults to `8080`." + keep,
				Optional:            true, Computed: true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Validators:    []validator.Int64{int64validator.Between(1, 65535)},
			},
			"rules_enabled":            keepBool("Generate block rules from the CrowdSec blocklists. They are applied to all interfaces, ipv4/v6, ingress and egress. If you disable this, you'll have to write your own rules to block anything. OPNsense defaults to `true`."),
			"rules_log":                keepBool("Enable log collection for CrowdSec's block rules. OPNsense defaults to `false`."),
			"rules_tag":                keepString("Add a tag to packets that are dropped by CrowdSec rules for diagnostic purposes. `\"\"` clears it.", alnum("the tag")),
			"firewall_bouncer_verbose": keepBool("Verbose /var/log/crowdsec/crowdsec-firewall-bouncer.log. Enable this for debugging. OPNsense defaults to `false`."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*crowdsec.General, error) {
	return &crowdsec.General{
		AgentEnabled:            tools.BoolToString(d.AgentEnabled.ValueBool()),
		LapiEnabled:             tools.BoolToString(d.LapiEnabled.ValueBool()),
		FirewallBouncerEnabled:  tools.BoolToString(d.FirewallBouncerEnabled.ValueBool()),
		EnrollKey:               d.EnrollKey.ValueString(),
		LapiManualConfiguration: tools.BoolToString(d.LapiManualConfiguration.ValueBool()),
		LapiListenAddress:       d.LapiListenAddress.ValueString(),
		LapiListenPort:          tools.Int64ToString(d.LapiListenPort.ValueInt64()),
		RulesEnabled:            tools.BoolToString(d.RulesEnabled.ValueBool()),
		RulesLog:                tools.BoolToString(d.RulesLog.ValueBool()),
		RulesTag:                d.RulesTag.ValueString(),
		FirewallVerbose:         tools.BoolToString(d.FirewallBouncerVerbose.ValueBool()),
	}, nil
}

func convertSettingsStructToSchema(d *crowdsec.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		AgentEnabled:            types.BoolValue(tools.StringToBool(d.AgentEnabled)),
		LapiEnabled:             types.BoolValue(tools.StringToBool(d.LapiEnabled)),
		FirewallBouncerEnabled:  types.BoolValue(tools.StringToBool(d.FirewallBouncerEnabled)),
		EnrollKey:               types.StringValue(d.EnrollKey),
		LapiManualConfiguration: types.BoolValue(tools.StringToBool(d.LapiManualConfiguration)),
		LapiListenAddress:       types.StringValue(d.LapiListenAddress),
		LapiListenPort:          types.Int64Value(tools.StringToInt64(d.LapiListenPort)),
		RulesEnabled:            types.BoolValue(tools.StringToBool(d.RulesEnabled)),
		RulesLog:                types.BoolValue(tools.StringToBool(d.RulesLog)),
		RulesTag:                types.StringValue(d.RulesTag),
		FirewallBouncerVerbose:  types.BoolValue(tools.StringToBool(d.FirewallVerbose)),
		Id:                      types.StringValue(settingsID),
	}, nil
}
