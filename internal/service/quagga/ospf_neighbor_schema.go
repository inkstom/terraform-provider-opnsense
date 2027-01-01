package quagga

import (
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

type ospfNeighborResourceModel struct {
	Enabled      types.Bool   `tfsdk:"enabled"`
	Description  types.String `tfsdk:"description"`
	Address      types.String `tfsdk:"address"`
	PollInterval types.Int64  `tfsdk:"poll_interval"`
	Priority     types.Int64  `tfsdk:"priority"`

	Id types.String `tfsdk:"id"`
}

// ospfOptionalInt is an Int64 attribute whose empty API value is `-1`.
func ospfOptionalInt(desc string, lo, hi int64) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: desc + " `-1` leaves it empty. Defaults to `-1`.",
		Optional:            true,
		Computed:            true,
		Default:             int64default.StaticInt64(-1),
		Validators:          []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.Between(lo, hi))},
	}
}

func ospfNeighborResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure static OSPF neighbors (Routing > OSPF > Neighbors), for non-broadcast networks. Requires the `os-frr` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this neighbor. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description for the neighbor. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"address": schema.StringAttribute{
				MarkdownDescription: "Specify the IP address of the OSPF neighbor.",
				Required:            true,
			},
			"poll_interval": ospfOptionalInt("The poll-interval specifies the rate for sending hello packets to neighbors that are not active. When the configured neighbor is discovered, hello packets will be sent at the rate of the hello-interval. The default poll-interval is 60 seconds (1 to 65535).", 1, 65535),
			"priority":      ospfOptionalInt("The priority is used to for the Designated Router (DR) election on non-broadcast multi-access networks (0 to 255).", 0, 255),
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the neighbor.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPFNeighborSchemaToStruct(d *ospfNeighborResourceModel) (*quagga.OSPFNeighbor, error) {
	return &quagga.OSPFNeighbor{
		Enabled:      tools.BoolToString(d.Enabled.ValueBool()),
		Description:  d.Description.ValueString(),
		Address:      d.Address.ValueString(),
		PollInterval: tools.Int64ToStringNegative(d.PollInterval.ValueInt64()),
		Priority:     tools.Int64ToStringNegative(d.Priority.ValueInt64()),
	}, nil
}

func convertOSPFNeighborStructToSchema(d *quagga.OSPFNeighbor) (*ospfNeighborResourceModel, error) {
	return &ospfNeighborResourceModel{
		Enabled:      types.BoolValue(tools.StringToBool(d.Enabled)),
		Description:  types.StringValue(d.Description),
		Address:      types.StringValue(d.Address),
		PollInterval: types.Int64Value(tools.StringToInt64(d.PollInterval)),
		Priority:     types.Int64Value(tools.StringToInt64(d.Priority)),
	}, nil
}
