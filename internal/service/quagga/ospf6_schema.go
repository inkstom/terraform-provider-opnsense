package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const ospf6ID = "quagga_ospf6"

type ospf6ResourceModel struct {
	Enabled         types.Bool   `tfsdk:"enabled"`
	CARPDemote      types.Bool   `tfsdk:"carp_demote"`
	RouterID        types.String `tfsdk:"router_id"`
	Originate       types.Bool   `tfsdk:"originate"`
	OriginateAlways types.Bool   `tfsdk:"originate_always"`
	OriginateMetric types.Int64  `tfsdk:"originate_metric"`

	Id types.String `tfsdk:"id"`
}

func ospf6ResourceSchema() schema.Schema {
	originateMetric := keepInt("Allows manipulation of the metric when advertising the default gateway (0 to 16777214).")
	originateMetric.Validators = []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.Between(0, 16777214))}

	return schema.Schema{
		MarkdownDescription: "OSPFv3 general settings (Routing > OSPFv3 > General). Requires the `os-frr` plugin, and `opnsense_quagga_settings` must be enabled for OSPFv3 to run. " +
			frrDaemonRestartNote + " " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + ospf6ID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":          tools.KeepBool("This will activate the OSPF service."),
			"carp_demote":      tools.KeepBool("Register CARP status monitor. When no neighbors are found, consider this node less attractive. Requires syslog enabled with \"Debugging\" logging. Incompatible with \"Enable CARP Failover\"."),
			"router_id":        tools.KeepString("Router ID as an IPv4 Address to uniquely identify the router. Empty lets FRR pick one."),
			"originate":        tools.KeepBool("This will send the information that we have a default gateway (Advertise Default Gateway)."),
			"originate_always": tools.KeepBool("Always sends default gateway information, regardless of availability."),
			"originate_metric": originateMetric,
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + ospf6ID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPF6SchemaToStruct(d *ospf6ResourceModel) (*quagga.QuaggaOSPF6, error) {
	return &quagga.QuaggaOSPF6{
		Enabled:         tools.BoolToString(d.Enabled.ValueBool()),
		CARPDemote:      tools.BoolToString(d.CARPDemote.ValueBool()),
		RouterID:        d.RouterID.ValueString(),
		Originate:       tools.BoolToString(d.Originate.ValueBool()),
		OriginateAlways: tools.BoolToString(d.OriginateAlways.ValueBool()),
		OriginateMetric: tools.Int64ToStringNegative(d.OriginateMetric.ValueInt64()),
	}, nil
}

func convertOSPF6StructToSchema(d *quagga.QuaggaOSPF6) (*ospf6ResourceModel, error) {
	return &ospf6ResourceModel{
		Enabled:         types.BoolValue(tools.StringToBool(d.Enabled)),
		CARPDemote:      types.BoolValue(tools.StringToBool(d.CARPDemote)),
		RouterID:        types.StringValue(d.RouterID),
		Originate:       types.BoolValue(tools.StringToBool(d.Originate)),
		OriginateAlways: types.BoolValue(tools.StringToBool(d.OriginateAlways)),
		OriginateMetric: types.Int64Value(tools.StringToInt64(d.OriginateMetric)),
		Id:              types.StringValue(ospf6ID),
	}, nil
}
