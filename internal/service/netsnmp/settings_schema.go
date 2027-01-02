package netsnmp

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/netsnmp"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "snmp_settings"

type settingsResourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled"`
	Community        types.String `tfsdk:"community"`
	Location         types.String `tfsdk:"location"`
	Contact          types.String `tfsdk:"contact"`
	Layer3Visibility types.Bool   `tfsdk:"layer3_visibility"`
	VersionOID       types.Bool   `tfsdk:"version_oid"`
	Agentx           types.Bool   `tfsdk:"agentx"`
	Observium        types.Bool   `tfsdk:"observium"`
	ListenAddresses  types.Set    `tfsdk:"listen_addresses"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Net-SNMP general settings (Services > Net-SNMP > General). Requires the `os-net-snmp` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"snmp_settings\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":           tools.KeepBool("This will activate the snmpd service."),
			"community":         tools.Sensitive(tools.KeepString("Set the community string to use.")),
			"location":          tools.KeepString("Set location where this unit is."),
			"contact":           tools.KeepString("Set the contact address to use."),
			"layer3_visibility": tools.KeepBool("Make this device visible as Layer 3 enabled."),
			"version_oid":       tools.KeepBool("This let you fetch the current installed version via .1.3.6.1.4.1.8072.1.3.2.3.1.2.7.118.101.114.115.105.111.110."),
			"agentx":            tools.KeepBool("Enable support for AgentX Application (FRR, others)."),
			"observium":         tools.KeepBool("Enable extended OIDs for Observium NMS."),
			"listen_addresses":  tools.KeepSet("Set the IP addresses the service should listen to. Empty listens on every address."),
			"id":                schema.StringAttribute{Computed: true, MarkdownDescription: "Always `snmp_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*netsnmp.General, error) {
	return &netsnmp.General{
		Enabled:         tools.BoolToString(d.Enabled.ValueBool()),
		Community:       d.Community.ValueString(),
		SysLocation:     d.Location.ValueString(),
		SysContact:      d.Contact.ValueString(),
		L3Visibility:    tools.BoolToString(d.Layer3Visibility.ValueBool()),
		VersionOid:      tools.BoolToString(d.VersionOID.ValueBool()),
		EnableAgentx:    tools.BoolToString(d.Agentx.ValueBool()),
		EnableObservium: tools.BoolToString(d.Observium.ValueBool()),
		Listen:          api.SelectedMapList(tools.SetToStringSlice(d.ListenAddresses)),
	}, nil
}

func convertSettingsStructToSchema(d *netsnmp.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:          types.BoolValue(tools.StringToBool(d.Enabled)),
		Community:        types.StringValue(d.Community),
		Location:         types.StringValue(d.SysLocation),
		Contact:          types.StringValue(d.SysContact),
		Layer3Visibility: types.BoolValue(tools.StringToBool(d.L3Visibility)),
		VersionOID:       types.BoolValue(tools.StringToBool(d.VersionOid)),
		Agentx:           types.BoolValue(tools.StringToBool(d.EnableAgentx)),
		Observium:        types.BoolValue(tools.StringToBool(d.EnableObservium)),
		ListenAddresses:  tools.StringSliceToSet(d.Listen),
		Id:               types.StringValue(settingsID),
	}, nil
}
