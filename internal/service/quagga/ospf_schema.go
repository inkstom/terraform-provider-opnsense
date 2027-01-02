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

const ospfID = "quagga_ospf"

type ospfResourceModel struct {
	Enabled             types.Bool   `tfsdk:"enabled"`
	CARPDemote          types.Bool   `tfsdk:"carp_demote"`
	RouterID            types.String `tfsdk:"router_id"`
	CostReference       types.Int64  `tfsdk:"cost_reference"`
	LogAdjacencyChanges types.Bool   `tfsdk:"log_adjacency_changes"`
	Originate           types.Bool   `tfsdk:"originate"`
	OriginateAlways     types.Bool   `tfsdk:"originate_always"`
	OriginateMetric     types.Int64  `tfsdk:"originate_metric"`

	Id types.String `tfsdk:"id"`
}

func ospfResourceSchema() schema.Schema {
	costReference := keepInt("Adjust the reference cost in Mbps for path calculation, useful when bundling interfaces for higher bandwidth (1 to 4294967).")
	costReference.Validators = []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 4294967))}
	originateMetric := keepInt("Allows manipulation of the metric when advertising the default gateway (0 to 16777214).")
	originateMetric.Validators = []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.Between(0, 16777214))}

	return schema.Schema{
		MarkdownDescription: "Quagga OSPF general settings (Routing > OSPF > General). Requires the `os-frr` plugin, and `opnsense_quagga_settings` must be enabled for OSPF to run. " +
			frrDaemonRestartNote + " " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + ospfID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":               tools.KeepBool("This will activate the OSPF service."),
			"carp_demote":           tools.KeepBool("Register CARP status monitor. When no neighbors are found, consider this node less attractive. Requires syslog enabled with \"Debugging\" logging. Incompatible with \"Enable CARP Failover\"."),
			"router_id":             tools.KeepString("If you have a CARP setup, you may want to configure a router id in case of a conflict."),
			"cost_reference":        costReference,
			"log_adjacency_changes": tools.KeepBool("If it should be logged when the topology of the area changes."),
			"originate":             tools.KeepBool("Advertise Default Gateway: this will send the information that we have a default gateway."),
			"originate_always":      tools.KeepBool("Always Advertise Default Gateway: always sends default gateway information, regardless of availability."),
			"originate_metric":      originateMetric,
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + ospfID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPFSchemaToStruct(d *ospfResourceModel) (*quagga.QuaggaOSPF, error) {
	return &quagga.QuaggaOSPF{
		Enabled:             tools.BoolToString(d.Enabled.ValueBool()),
		CARPDemote:          tools.BoolToString(d.CARPDemote.ValueBool()),
		RouterID:            d.RouterID.ValueString(),
		CostReference:       tools.Int64ToStringNegative(d.CostReference.ValueInt64()),
		LogAdjacencyChanges: tools.BoolToString(d.LogAdjacencyChanges.ValueBool()),
		Originate:           tools.BoolToString(d.Originate.ValueBool()),
		OriginateAlways:     tools.BoolToString(d.OriginateAlways.ValueBool()),
		OriginateMetric:     tools.Int64ToStringNegative(d.OriginateMetric.ValueInt64()),
	}, nil
}

func convertOSPFStructToSchema(d *quagga.QuaggaOSPF) (*ospfResourceModel, error) {
	return &ospfResourceModel{
		Enabled:             types.BoolValue(tools.StringToBool(d.Enabled)),
		CARPDemote:          types.BoolValue(tools.StringToBool(d.CARPDemote)),
		RouterID:            types.StringValue(d.RouterID),
		CostReference:       types.Int64Value(tools.StringToInt64(d.CostReference)),
		LogAdjacencyChanges: types.BoolValue(tools.StringToBool(d.LogAdjacencyChanges)),
		Originate:           types.BoolValue(tools.StringToBool(d.Originate)),
		OriginateAlways:     types.BoolValue(tools.StringToBool(d.OriginateAlways)),
		OriginateMetric:     types.Int64Value(tools.StringToInt64(d.OriginateMetric)),
		Id:                  types.StringValue(ospfID),
	}, nil
}
