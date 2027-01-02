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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ospfNetworkResourceModel struct {
	Enabled   types.Bool   `tfsdk:"enabled"`
	IPAddress types.String `tfsdk:"ip_address"`
	Netmask   types.Int64  `tfsdk:"netmask"`
	Area      types.String `tfsdk:"area"`

	Id types.String `tfsdk:"id"`
}

func ospfNetworkResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure networks OSPF runs on (Routing > OSPF > Networks)." + ospfFRR2Note,
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this network. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"ip_address": schema.StringAttribute{
				MarkdownDescription: "Specifies the network address (e.g., 192.168.1.0) to include in OSPF.",
				Required:            true,
			},
			"netmask": schema.Int64Attribute{
				MarkdownDescription: "Defines the network mask (e.g., 24) for the specified network. Defaults to `24`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(24),
				Validators:          []validator.Int64{int64validator.Between(0, 32)},
			},
			"area": schema.StringAttribute{
				MarkdownDescription: "ID of the `opnsense_quagga_ospf_area` for this network.",
				Required:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the network.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPFNetworkSchemaToStruct(d *ospfNetworkResourceModel) (*quagga.OSPFNetwork, error) {
	return &quagga.OSPFNetwork{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		IPAddr:  d.IPAddress.ValueString(),
		NetMask: tools.Int64ToString(d.Netmask.ValueInt64()),
		Area:    api.SelectedMap(d.Area.ValueString()),
	}, nil
}

func convertOSPFNetworkStructToSchema(d *quagga.OSPFNetwork) (*ospfNetworkResourceModel, error) {
	return &ospfNetworkResourceModel{
		Enabled:   types.BoolValue(tools.StringToBool(d.Enabled)),
		IPAddress: types.StringValue(d.IPAddr),
		Netmask:   types.Int64Value(tools.StringToInt64(d.NetMask)),
		Area:      types.StringValue(d.Area.String()),
	}, nil
}
