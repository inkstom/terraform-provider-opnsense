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

type ospfRedistributionResourceModel struct {
	Enabled      types.Bool   `tfsdk:"enabled"`
	Description  types.String `tfsdk:"description"`
	Redistribute types.String `tfsdk:"redistribute"`
	RouteMap     types.String `tfsdk:"route_map"`

	Id types.String `tfsdk:"id"`
}

func ospfRedistributionResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Redistributes routes from another source into OSPF (Routing > OSPF > Redistribution). Requires the `os-frr` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this redistribution. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description for this redistribution. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"redistribute": schema.StringAttribute{
				MarkdownDescription: "Select routing sources to redistribute to other nodes: one of `bgp`, `connected`, `kernel`, `rip`, `static`.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf("bgp", "connected", "kernel", "rip", "static")},
			},
			"route_map": schema.StringAttribute{
				MarkdownDescription: "ID of an optional `opnsense_quagga_ospf_routemap` to apply to this redistribution." + ospfGroupedNote + " Defaults to `\"\"` (none).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the redistribution.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPFRedistributionSchemaToStruct(d *ospfRedistributionResourceModel) (*quagga.OSPFRedistribution, error) {
	return &quagga.OSPFRedistribution{
		Enabled:        tools.BoolToString(d.Enabled.ValueBool()),
		Description:    d.Description.ValueString(),
		Redistribute:   api.SelectedMap(d.Redistribute.ValueString()),
		LinkedRouteMap: api.SelectedMap(d.RouteMap.ValueString()),
	}, nil
}

func convertOSPFRedistributionStructToSchema(d *quagga.OSPFRedistribution) (*ospfRedistributionResourceModel, error) {
	return &ospfRedistributionResourceModel{
		Enabled:      types.BoolValue(tools.StringToBool(d.Enabled)),
		Description:  types.StringValue(d.Description),
		Redistribute: types.StringValue(d.Redistribute.String()),
		RouteMap:     types.StringValue(d.LinkedRouteMap.String()),
	}, nil
}
