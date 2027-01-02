package lldpd

import (
	"github.com/browningluke/opnsense-go/pkg/lldpd"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "lldpd_settings"

type settingsResourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled"`
	Cdp              types.Bool   `tfsdk:"cdp"`
	Fdp              types.Bool   `tfsdk:"fdp"`
	Edp              types.Bool   `tfsdk:"edp"`
	Sonmp            types.Bool   `tfsdk:"sonmp"`
	Agentx           types.Bool   `tfsdk:"agentx"`
	InterfacePattern types.String `tfsdk:"interface_pattern"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "LLDPd settings (Services > LLDPd > General). Requires the `os-lldpd` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"lldpd_settings\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":           tools.KeepBool("This will activate the LLDPD service."),
			"cdp":               tools.KeepBool("This will activate the Cisco Discovery Protocol."),
			"fdp":               tools.KeepBool("This will activate the Foundry Discovery Protocol."),
			"edp":               tools.KeepBool("This will activate the Extreme Discovery Protocol."),
			"sonmp":             tools.KeepBool("This will activate the SONMP Protocol by Nortel."),
			"agentx":            tools.KeepBool("This will enable AgentX support, which can then be queried via SNMP."),
			"interface_pattern": tools.KeepString("Select the interfaces you want or you do not want LLDPd send and receive packets. Be sure to set the physical names and not the interface name set via the UI. Default is to use every interface. You can set very complex rules here, but be sure to use correct syntax or LLDPd will not start. For example, with igb*,!igb1,!igb2 lldpd will only use interfaces starting by igb with the exception of igb1 and igb2. While with *,!igb*,!!igb1 lldpd will use all interfaces, except interfaces starting by igb with the exception of igb1."),
			"id":                schema.StringAttribute{Computed: true, MarkdownDescription: "Always `lldpd_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*lldpd.General, error) {
	return &lldpd.General{
		Enabled:   tools.BoolToString(d.Enabled.ValueBool()),
		Cdp:       tools.BoolToString(d.Cdp.ValueBool()),
		Fdp:       tools.BoolToString(d.Fdp.ValueBool()),
		Edp:       tools.BoolToString(d.Edp.ValueBool()),
		Sonmp:     tools.BoolToString(d.Sonmp.ValueBool()),
		AgentX:    tools.BoolToString(d.Agentx.ValueBool()),
		Interface: d.InterfacePattern.ValueString(),
	}, nil
}

func convertSettingsStructToSchema(d *lldpd.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:          types.BoolValue(tools.StringToBool(d.Enabled)),
		Cdp:              types.BoolValue(tools.StringToBool(d.Cdp)),
		Fdp:              types.BoolValue(tools.StringToBool(d.Fdp)),
		Edp:              types.BoolValue(tools.StringToBool(d.Edp)),
		Sonmp:            types.BoolValue(tools.StringToBool(d.Sonmp)),
		Agentx:           types.BoolValue(tools.StringToBool(d.AgentX)),
		InterfacePattern: types.StringValue(d.Interface),
		Id:               types.StringValue(settingsID),
	}, nil
}
