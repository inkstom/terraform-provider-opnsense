package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ospfRouteMapResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Name        types.String `tfsdk:"name"`
	Action      types.String `tfsdk:"action"`
	RouteMapID  types.Int64  `tfsdk:"route_map_id"`
	PrefixLists types.Set    `tfsdk:"prefix_lists"`
	Set         types.String `tfsdk:"set"`

	Id types.String `tfsdk:"id"`
}

func ospfRouteMapResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure route map entries for OSPF (Routing > OSPF > Route Maps). Requires the `os-frr` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this route map entry. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Route-map name for matching and setting patterns, enabled via redistribution.",
				Required:            true,
			},
			"action": schema.StringAttribute{
				MarkdownDescription: "Set permit for match or deny to negate the rule. Defaults to `\"permit\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("permit"),
				Validators:          []validator.String{stringvalidator.OneOf("permit", "deny")},
			},
			"route_map_id": schema.Int64Attribute{
				MarkdownDescription: "Route-map ID between 10 and 99. Entries added in order of insertion.",
				Required:            true,
				Validators:          []validator.Int64{int64validator.Between(10, 99)},
			},
			"prefix_lists": schema.SetAttribute{
				MarkdownDescription: "IDs of `opnsense_quagga_ospf_prefixlist` entries to match on." + ospfGroupedNote + " Defaults to `[]`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"set": schema.StringAttribute{
				MarkdownDescription: "Free text field for your set. You can set e.g. `local-preference 300` or `community 1:1` (http://docs.frrouting.org/en/latest/routemap.html#route-map-set-command). Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the route map entry.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPFRouteMapSchemaToStruct(d *ospfRouteMapResourceModel) (*quagga.OSPFRouteMap, error) {
	return &quagga.OSPFRouteMap{
		Enabled:    tools.BoolToString(d.Enabled.ValueBool()),
		Name:       d.Name.ValueString(),
		Action:     api.SelectedMap(d.Action.ValueString()),
		RouteMapID: tools.Int64ToString(d.RouteMapID.ValueInt64()),
		PrefixList: tools.SetToStringSlice(d.PrefixLists),
		Set:        d.Set.ValueString(),
	}, nil
}

func convertOSPFRouteMapStructToSchema(d *quagga.OSPFRouteMap) (*ospfRouteMapResourceModel, error) {
	return &ospfRouteMapResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:        types.StringValue(d.Name),
		Action:      types.StringValue(d.Action.String()),
		RouteMapID:  types.Int64Value(tools.StringToInt64(d.RouteMapID)),
		PrefixLists: tools.StringSliceToSet(d.PrefixList),
		Set:         types.StringValue(d.Set),
	}, nil
}
