package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type bfdNeighborResourceModel struct {
	Enabled          types.Bool   `tfsdk:"enabled"`
	Description      types.String `tfsdk:"description"`
	PeerIP           types.String `tfsdk:"peer_ip"`
	MultiHop         types.Bool   `tfsdk:"multi_hop"`
	LocalIP          types.String `tfsdk:"local_ip"`
	Interface        types.String `tfsdk:"interface"`
	DetectMultiplier types.Int64  `tfsdk:"detect_multiplier"`
	ReceiveInterval  types.Int64  `tfsdk:"receive_interval"`
	TransmitInterval types.Int64  `tfsdk:"transmit_interval"`

	Id types.String `tfsdk:"id"`
}

func bfdNeighborResourceSchema() schema.Schema {
	optString := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `\"\"`.", Optional: true, Computed: true, Default: stringdefault.StaticString("")}
	}
	interval := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + " Must be between 10 and 4294967. Defaults to `300`.", Optional: true, Computed: true,
			Default: int64default.StaticInt64(300), Validators: []validator.Int64{int64validator.Between(10, 4294967)}}
	}
	return schema.Schema{
		MarkdownDescription: "A BFD peer (Routing > BFD > Neighbors). Requires the `os-frr` plugin; BFD only runs while `opnsense_quagga_bfd` and `opnsense_quagga_settings` are enabled.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this neighbor. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"description": optString("Set an optional description for this neighbor."),
			"peer_ip": schema.StringAttribute{
				MarkdownDescription: "Specify the IP of your neighbor.",
				Required:            true,
			},
			"multi_hop": schema.BoolAttribute{
				MarkdownDescription: "Multihop tells the BFD daemon that we should expect packets with TTL less than 254 (because it will take more than one hop) and to listen on the multihop port (4784). When using multi-hop mode echo-mode will not work (see RFC 5883 section 3). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"local_ip":  optString("Local IP address to bind and send packets from. Mandatory for IPv6 peers."),
			"interface": optString("Select interface to use for this BFD peer, e.g. `wan`."),
			"detect_multiplier": schema.Int64Attribute{
				MarkdownDescription: "Configures the detection multiplier to determine packet loss. The remote transmission interval will be multiplied by this value to determine the connection loss detection timer. Must be between 1 and 255. Defaults to `3`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(3),
				Validators:          []validator.Int64{int64validator.Between(1, 255)},
			},
			"receive_interval":  interval("Configures the minimum interval in milliseconds that this system is capable of receiving control packets."),
			"transmit_interval": interval("The minimum transmission interval in milliseconds (less jitter) that this system wants to use to send BFD control packets."),
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the neighbor.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertBFDNeighborSchemaToStruct(d *bfdNeighborResourceModel) (*quagga.BFDNeighbor, error) {
	return &quagga.BFDNeighbor{
		Enabled:          tools.BoolToString(d.Enabled.ValueBool()),
		Description:      d.Description.ValueString(),
		Address:          d.PeerIP.ValueString(),
		MultiHop:         tools.BoolToString(d.MultiHop.ValueBool()),
		LocalAddress:     d.LocalIP.ValueString(),
		InterfaceName:    api.SelectedMap(d.Interface.ValueString()),
		DetectMultiplier: tools.Int64ToString(d.DetectMultiplier.ValueInt64()),
		ReceiveInterval:  tools.Int64ToString(d.ReceiveInterval.ValueInt64()),
		TransmitInterval: tools.Int64ToString(d.TransmitInterval.ValueInt64()),
	}, nil
}

func convertBFDNeighborStructToSchema(d *quagga.BFDNeighbor) (*bfdNeighborResourceModel, error) {
	return &bfdNeighborResourceModel{
		Enabled:          types.BoolValue(tools.StringToBool(d.Enabled)),
		Description:      types.StringValue(d.Description),
		PeerIP:           types.StringValue(d.Address),
		MultiHop:         types.BoolValue(tools.StringToBool(d.MultiHop)),
		LocalIP:          types.StringValue(d.LocalAddress),
		Interface:        types.StringValue(d.InterfaceName.String()),
		DetectMultiplier: types.Int64Value(tools.StringToInt64(d.DetectMultiplier)),
		ReceiveInterval:  types.Int64Value(tools.StringToInt64(d.ReceiveInterval)),
		TransmitInterval: types.Int64Value(tools.StringToInt64(d.TransmitInterval)),
	}, nil
}
