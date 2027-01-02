package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const generalID = "quagga_settings"

type generalResourceModel struct {
	Enabled       types.Bool   `tfsdk:"enabled"`
	Profile       types.String `tfsdk:"profile"`
	CarpFailover  types.Bool   `tfsdk:"carp_failover"`
	SNMPAgentX    types.Bool   `tfsdk:"snmp_agentx"`
	Logging       types.Bool   `tfsdk:"logging"`
	LogLevel      types.String `tfsdk:"log_level"`
	FirewallRules types.Bool   `tfsdk:"firewall_rules"`
	ManualConfig  types.Bool   `tfsdk:"manual_config"`

	Id types.String `tfsdk:"id"`
}

func generalResourceSchema() schema.Schema {
	profile := tools.KeepString("Control FRR's default profile: `traditional` reflects defaults adhering mostly to IETF standards or common practices in wide-area internet routing. `datacenter` reflects a single administrative domain with intradomain links using aggressive timers. OPNsense defaults to `traditional`.")
	profile.Validators = []validator.String{stringvalidator.OneOf("traditional", "datacenter")}
	logLevel := tools.KeepString("This is the detail level of the log. A higher level means more data is logged. One of `critical`, `emergencies`, `errors`, `alerts`, `warnings`, `notifications`, `informational`, `debugging`. OPNsense defaults to `notifications`.")
	logLevel.Validators = []validator.String{stringvalidator.OneOf(
		"critical", "emergencies", "errors", "alerts", "warnings", "notifications", "informational", "debugging",
	)}

	return schema.Schema{
		MarkdownDescription: "FRR general settings (Routing > General). Requires the `os-frr` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + generalID + "\"`); " +
			"destroying it only removes it from state and leaves the routing service as it is.",
		Attributes: map[string]schema.Attribute{
			"enabled":        tools.KeepBool("This will activate the routing service. Without enabling it globally, none of the individual services will run. OPNsense defaults to `false`."),
			"profile":        profile,
			"carp_failover":  tools.KeepBool("This will activate the routing service only on the master device. The backup device will stop the service completely. OPNsense defaults to `false`."),
			"snmp_agentx":    tools.KeepBool("This will activate support for Net-SNMP AgentX. OPNsense defaults to `false`."),
			"logging":        tools.KeepBool("Sends logs to the OPNsense integrated syslog-ng service. OPNsense defaults to `true`."),
			"log_level":      logLevel,
			"firewall_rules": tools.KeepBool("Enable automatically created firewall rules, when additional policies are needed, disable this and define your own custom policies in the Firewall section. OPNsense defaults to `true`."),
			"manual_config":  tools.KeepBool("Disable configuration file generation and manage the file (`/usr/local/etc/frr/frr.conf`) manually. OPNsense 26.7 (os-frr 2.x) and later; older versions ignore it and read it back as `false`. OPNsense defaults to `false`."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + generalID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertGeneralSchemaToStruct(d *generalResourceModel) (*quagga.QuaggaGeneral, error) {
	return &quagga.QuaggaGeneral{
		Enabled:      tools.BoolToString(d.Enabled.ValueBool()),
		Profile:      api.SelectedMap(d.Profile.ValueString()),
		EnableCarp:   tools.BoolToString(d.CarpFailover.ValueBool()),
		EnableSNMP:   tools.BoolToString(d.SNMPAgentX.ValueBool()),
		EnableSyslog: tools.BoolToString(d.Logging.ValueBool()),
		SyslogLevel:  api.SelectedMap(d.LogLevel.ValueString()),
		FWRules:      tools.BoolToString(d.FirewallRules.ValueBool()),
		ManualConfig: tools.BoolToString(d.ManualConfig.ValueBool()),
	}, nil
}

func convertGeneralStructToSchema(d *quagga.QuaggaGeneral) (*generalResourceModel, error) {
	return &generalResourceModel{
		Enabled:       types.BoolValue(tools.StringToBool(d.Enabled)),
		Profile:       types.StringValue(d.Profile.String()),
		CarpFailover:  types.BoolValue(tools.StringToBool(d.EnableCarp)),
		SNMPAgentX:    types.BoolValue(tools.StringToBool(d.EnableSNMP)),
		Logging:       types.BoolValue(tools.StringToBool(d.EnableSyslog)),
		LogLevel:      types.StringValue(d.SyslogLevel.String()),
		FirewallRules: types.BoolValue(tools.StringToBool(d.FWRules)),
		ManualConfig:  types.BoolValue(tools.StringToBool(d.ManualConfig)),
		Id:            types.StringValue(generalID),
	}, nil
}
