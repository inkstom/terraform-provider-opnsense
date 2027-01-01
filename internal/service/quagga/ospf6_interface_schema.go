package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ospf6InterfaceResourceModel struct {
	Enabled            types.Bool   `tfsdk:"enabled"`
	Interface          types.String `tfsdk:"interface"`
	Area               types.String `tfsdk:"area"`
	Passive            types.Bool   `tfsdk:"passive"`
	Cost               types.Int64  `tfsdk:"cost"`
	CostDemoted        types.Int64  `tfsdk:"cost_demoted"`
	CARPDependOn       types.String `tfsdk:"carp_depend_on"`
	HelloInterval      types.Int64  `tfsdk:"hello_interval"`
	DeadInterval       types.Int64  `tfsdk:"dead_interval"`
	RetransmitInterval types.Int64  `tfsdk:"retransmit_interval"`
	TransmitDelay      types.Int64  `tfsdk:"transmit_delay"`
	Priority           types.Int64  `tfsdk:"priority"`
	BFD                types.Bool   `tfsdk:"bfd"`
	NetworkType        types.String `tfsdk:"network_type"`

	Id types.String `tfsdk:"id"`
}

func ospf6InterfaceResourceSchema() schema.Schema {
	optBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Defaults to `false`.",
			Optional: true, Computed: true, Default: booldefault.StaticBool(false)}
	}

	return schema.Schema{
		MarkdownDescription: "OSPFv3 settings for one interface (Routing > OSPFv3 > Interfaces). Requires the `os-frr` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this interface. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Select an interface where this settings apply to, e.g. `lan` or `lo0`.",
				Required:            true,
			},
			"area": schema.StringAttribute{
				MarkdownDescription: "Select the explicitly configured OSPF area for this interface: the ID of an `opnsense_quagga_ospf6_area` " +
					"on os-frr 2.x (OPNsense 26.7 and later), the dotted area ID (e.g. `0.0.0.0`) on os-frr 1.x.",
				Required: true,
			},
			"passive": optBool("Disables OSPF Hello packets on the interface, preventing neighbor relationships (used for security or optimization)."),
			"cost":    ospfOptionalInt("Sets the OSPF metric for path selection; lower costs are preferred paths within the area (0 to 4294967295).", 0, 4294967295),
			"cost_demoted": ospfOptionalInt("Specifies metric cost when interface is in backup mode via CARP, deprioritizing paths dynamically "+
				"(1 to 65535).", 1, 65535),
			"carp_depend_on": schema.StringAttribute{
				MarkdownDescription: "Links the interface cost to a CARP VHID, adjusting costs based on primary or backup status. " +
					"Takes the CARP virtual IP's address. Defaults to `\"\"` (none).",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(""),
			},
			"hello_interval": ospfOptionalInt("Sets frequency (in seconds) of Hello packets to maintain OSPF neighbor relationships.", 0, 4294967295),
			"dead_interval":  ospfOptionalInt("Defines the timeout period for OSPF neighbors; after this period, the neighbor is marked as down.", 0, 4294967295),
			"retransmit_interval": ospfOptionalInt("Time (seconds) to wait before resending Link-State Advertisements (LSAs) if acknowledgment "+
				"is delayed.", 0, 4294967295),
			"transmit_delay": ospfOptionalInt("Configures the hold time before LSAs are resent, accommodating slow or high-latency links.", 0, 4294967295),
			"priority":       ospfOptionalInt("Determines the likelihood of becoming a Designated Router; higher values increase priority.", 0, 4294967295),
			"bfd":            optBool("Activates Bidirectional Forwarding Detection for rapid link failure detection; peer configuration required."),
			"network_type": schema.StringAttribute{
				MarkdownDescription: "Defines the OSPF network type, impacting adjacency and LSA flooding methods: `broadcast` " +
					"(broadcast multi-access network) or `point-to-point`. Defaults to `\"\"` (FRR's default for the interface).",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(""),
				Validators: []validator.String{stringvalidator.OneOf("", "broadcast", "point-to-point")},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the interface entry.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPF6InterfaceSchemaToStruct(d *ospf6InterfaceResourceModel) (*quagga.OSPF6Interface, error) {
	return &quagga.OSPF6Interface{
		Enabled:            tools.BoolToString(d.Enabled.ValueBool()),
		InterfaceName:      api.SelectedMap(d.Interface.ValueString()),
		Area:               api.SelectedMap(d.Area.ValueString()),
		Passive:            tools.BoolToString(d.Passive.ValueBool()),
		Cost:               tools.Int64ToStringNegative(d.Cost.ValueInt64()),
		CostDemoted:        tools.Int64ToStringNegative(d.CostDemoted.ValueInt64()),
		CARPDependOn:       api.SelectedMap(d.CARPDependOn.ValueString()),
		HelloInterval:      tools.Int64ToStringNegative(d.HelloInterval.ValueInt64()),
		DeadInterval:       tools.Int64ToStringNegative(d.DeadInterval.ValueInt64()),
		RetransmitInterval: tools.Int64ToStringNegative(d.RetransmitInterval.ValueInt64()),
		TransmitDelay:      tools.Int64ToStringNegative(d.TransmitDelay.ValueInt64()),
		Priority:           tools.Int64ToStringNegative(d.Priority.ValueInt64()),
		BFD:                tools.BoolToString(d.BFD.ValueBool()),
		NetworkType:        api.SelectedMap(d.NetworkType.ValueString()),
	}, nil
}

func convertOSPF6InterfaceStructToSchema(d *quagga.OSPF6Interface) (*ospf6InterfaceResourceModel, error) {
	return &ospf6InterfaceResourceModel{
		Enabled:            types.BoolValue(tools.StringToBool(d.Enabled)),
		Interface:          types.StringValue(d.InterfaceName.String()),
		Area:               types.StringValue(d.Area.String()),
		Passive:            types.BoolValue(tools.StringToBool(d.Passive)),
		Cost:               types.Int64Value(tools.StringToInt64(d.Cost)),
		CostDemoted:        types.Int64Value(tools.StringToInt64(d.CostDemoted)),
		CARPDependOn:       types.StringValue(d.CARPDependOn.String()),
		HelloInterval:      types.Int64Value(tools.StringToInt64(d.HelloInterval)),
		DeadInterval:       types.Int64Value(tools.StringToInt64(d.DeadInterval)),
		RetransmitInterval: types.Int64Value(tools.StringToInt64(d.RetransmitInterval)),
		TransmitDelay:      types.Int64Value(tools.StringToInt64(d.TransmitDelay)),
		Priority:           types.Int64Value(tools.StringToInt64(d.Priority)),
		BFD:                types.BoolValue(tools.StringToBool(d.BFD)),
		NetworkType:        types.StringValue(d.NetworkType.String()),
	}, nil
}
