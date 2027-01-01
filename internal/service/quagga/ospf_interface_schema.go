package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ospfInterfaceResourceModel struct {
	Enabled            types.Bool   `tfsdk:"enabled"`
	Interface          types.String `tfsdk:"interface"`
	Passive            types.Bool   `tfsdk:"passive"`
	AuthType           types.String `tfsdk:"auth_type"`
	AuthKey            types.String `tfsdk:"auth_key"`
	AuthKeyID          types.Int64  `tfsdk:"auth_key_id"`
	Area               types.String `tfsdk:"area"`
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
	P2MPOptions        types.String `tfsdk:"p2mp_options"`

	Id types.String `tfsdk:"id"`
}

func ospfInterfaceResourceSchema() schema.Schema {
	optString := func(desc string, oneOf ...string) schema.StringAttribute {
		a := schema.StringAttribute{MarkdownDescription: desc + " Defaults to `\"\"`.", Optional: true, Computed: true, Default: stringdefault.StaticString("")}
		if len(oneOf) > 0 {
			a.Validators = []validator.String{stringvalidator.OneOf(oneOf...)}
		}
		return a
	}
	optBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Defaults to `false`.", Optional: true, Computed: true, Default: booldefault.StaticBool(false)}
	}
	authKey := optString("Specifies a password or key used for plain or MD5 authentication.")
	authKey.Sensitive = true

	return schema.Schema{
		MarkdownDescription: "Configure OSPF on an interface (Routing > OSPF > Interfaces)." + ospfFRR2Note,
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable OSPF on this interface. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Select an interface where this settings apply, e.g. `lan`.",
				Required:            true,
			},
			"passive":   optBool("Disables OSPF Hello packets on the interface, preventing neighbor relationships."),
			"auth_type": optString("Defines security method for OSPF exchanges (`\"\"` for none, `plain`, or `message-digest` for MD5) to prevent unauthorized updates.", "", "plain", "message-digest"),
			"auth_key":  authKey,
			"auth_key_id": schema.Int64Attribute{
				MarkdownDescription: "Numeric identifier for MD5 authentication, ensuring correct key selection (1 to 255). Defaults to `1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
				Validators:          []validator.Int64{int64validator.Between(1, 255)},
			},
			"area":                optString("ID of the explicitly configured `opnsense_quagga_ospf_area` for this interface."),
			"cost":                ospfOptionalInt("Sets the OSPF metric for path selection; lower costs are preferred paths within the area (1 to 65535).", 1, 65535),
			"cost_demoted":        ospfOptionalInt("Specifies metric cost when interface is in backup mode via CARP, deprioritizing paths dynamically (1 to 65535).", 1, 65535),
			"carp_depend_on":      optString("Links the interface cost to a CARP VHID, adjusting costs based on primary or backup status."),
			"hello_interval":      ospfOptionalInt("Sets frequency (in seconds) of Hello packets to maintain OSPF neighbor relationships.", 0, 4294967295),
			"dead_interval":       ospfOptionalInt("Defines the timeout period for OSPF neighbors; after this period, the neighbor is marked as down.", 0, 4294967295),
			"retransmit_interval": ospfOptionalInt("Time (seconds) to wait before resending Link-State Advertisements (LSAs) if acknowledgment is delayed.", 0, 4294967295),
			"transmit_delay":      ospfOptionalInt("Configures the hold time before LSAs are resent, accommodating slow or high-latency links.", 0, 4294967295),
			"priority":            ospfOptionalInt("Determines the likelihood of becoming a Designated Router; higher values increase priority.", 0, 4294967295),
			"bfd":                 optBool("Activates Bidirectional Forwarding Detection for rapid link failure detection; peer configuration required."),
			"network_type": optString("Defines the OSPF network type, impacting adjacency and LSA flooding methods: `broadcast`, `non-broadcast` (NBMA, requires manual neighbor setup), `point-to-multipoint` or `point-to-point`; `\"\"` uses FRR's default.",
				"", "broadcast", "non-broadcast", "point-to-multipoint", "point-to-point"),
			"p2mp_options": optString("Only for the `point-to-multipoint` network type. `non-broadcast`: Disables multicast/broadcast, OSPF neighbors must be manually configured. `delay-reflood`: Delays LSA flooding until retransmission timer expires if no ACK received.",
				"", "delay-reflood", "non-broadcast"),
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the interface entry.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPFInterfaceSchemaToStruct(d *ospfInterfaceResourceModel) (*quagga.OSPFInterface, error) {
	return &quagga.OSPFInterface{
		Enabled:            tools.BoolToString(d.Enabled.ValueBool()),
		InterfaceName:      api.SelectedMap(d.Interface.ValueString()),
		Passive:            tools.BoolToString(d.Passive.ValueBool()),
		AuthType:           api.SelectedMap(d.AuthType.ValueString()),
		AuthKey:            d.AuthKey.ValueString(),
		AuthKeyID:          tools.Int64ToString(d.AuthKeyID.ValueInt64()),
		Area:               api.SelectedMap(d.Area.ValueString()),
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
		P2MPOptions:        api.SelectedMap(d.P2MPOptions.ValueString()),
	}, nil
}

func convertOSPFInterfaceStructToSchema(d *quagga.OSPFInterface) (*ospfInterfaceResourceModel, error) {
	return &ospfInterfaceResourceModel{
		Enabled:            types.BoolValue(tools.StringToBool(d.Enabled)),
		Interface:          types.StringValue(d.InterfaceName.String()),
		Passive:            types.BoolValue(tools.StringToBool(d.Passive)),
		AuthType:           types.StringValue(d.AuthType.String()),
		AuthKey:            types.StringValue(d.AuthKey),
		AuthKeyID:          types.Int64Value(tools.StringToInt64(d.AuthKeyID)),
		Area:               types.StringValue(d.Area.String()),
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
		P2MPOptions:        types.StringValue(d.P2MPOptions.String()),
	}, nil
}
