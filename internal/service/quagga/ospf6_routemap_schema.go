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

type ospf6RouteMapResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Name        types.String `tfsdk:"name"`
	Action      types.String `tfsdk:"action"`
	RouteMapID  types.Int64  `tfsdk:"route_map_id"`
	PrefixLists types.Set    `tfsdk:"prefix_lists"`
	Set         types.String `tfsdk:"set"`

	Id types.String `tfsdk:"id"`
}

func ospf6RouteMapResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An OSPFv3 route map entry (Routing > OSPFv3 > Route Maps). Requires the `os-frr` plugin.",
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
				MarkdownDescription: "IDs of `opnsense_quagga_ospf6_prefixlist` entries to match on." + ospfGroupedNote + " Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"set": schema.StringAttribute{
				MarkdownDescription: "Free text field for your set. You can set e.g. `local-preference 300` or `community 1:1` " +
					"(http://docs.frrouting.org/en/latest/routemap.html#route-map-set-command). Defaults to `\"\"`.",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the route map entry.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPF6RouteMapSchemaToStruct(d *ospf6RouteMapResourceModel) (*quagga.OSPF6RouteMap, error) {
	return &quagga.OSPF6RouteMap{
		Enabled:    tools.BoolToString(d.Enabled.ValueBool()),
		Name:       d.Name.ValueString(),
		Action:     api.SelectedMap(d.Action.ValueString()),
		RouteMapID: tools.Int64ToString(d.RouteMapID.ValueInt64()),
		PrefixList: api.SelectedMapList(tools.SetToStringSlice(d.PrefixLists)),
		Set:        d.Set.ValueString(),
	}, nil
}

func convertOSPF6RouteMapStructToSchema(d *quagga.OSPF6RouteMap) (*ospf6RouteMapResourceModel, error) {
	return &ospf6RouteMapResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:        types.StringValue(d.Name),
		Action:      types.StringValue(d.Action.String()),
		RouteMapID:  types.Int64Value(tools.StringToInt64(d.RouteMapID)),
		PrefixLists: tools.StringSliceToSet(d.PrefixList),
		Set:         types.StringValue(d.Set),
	}, nil
}
