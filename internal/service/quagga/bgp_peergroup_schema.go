package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type bgpPeerGroupResourceModel struct {
	Enabled       types.Bool   `tfsdk:"enabled"`
	Name          types.String `tfsdk:"name"`
	RemoteASMode  types.String `tfsdk:"remote_as_mode"`
	RemoteAS      types.Int64  `tfsdk:"remote_as"`
	Family        types.Set    `tfsdk:"family"`
	ListenRanges  types.Set    `tfsdk:"listen_ranges"`
	UpdateSource  types.String `tfsdk:"update_source"`
	NextHopSelf   types.Bool   `tfsdk:"next_hop_self"`
	DefaultRoute  types.Bool   `tfsdk:"default_route"`
	PrefixListIn  types.String `tfsdk:"prefix_list_in"`
	PrefixListOut types.String `tfsdk:"prefix_list_out"`
	RouteMapIn    types.String `tfsdk:"route_map_in"`
	RouteMapOut   types.String `tfsdk:"route_map_out"`

	Id types.String `tfsdk:"id"`
}

func bgpPeerGroupResourceSchema() schema.Schema {
	optString := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `\"\"`.", Optional: true, Computed: true, Default: stringdefault.StaticString("")}
	}
	optBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + " Defaults to `false`.", Optional: true, Computed: true, Default: booldefault.StaticBool(false)}
	}
	remoteASMode := optString("`\"\"` will use the number specified in `remote_as`, while `external` or `internal` will ignore it in favor of the alternative `remote-as internal` and `remote-as external` settings.")
	remoteASMode.Validators = []validator.String{stringvalidator.OneOf("", "internal", "external")}

	return schema.Schema{
		MarkdownDescription: "A BGP peer group (Routing > BGP > Peer Groups). Requires the `os-frr` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this peer group. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the peer group.",
				Required:            true,
			},
			"remote_as_mode": remoteASMode,
			"remote_as": schema.Int64Attribute{
				MarkdownDescription: "Remote AS for the peer group. `-1` leaves it empty. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
			},
			"family": schema.SetAttribute{
				MarkdownDescription: "Select which address families to activate for this peer group: `ipv4`, `ipv6`. Defaults to `[\"ipv4\"]`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{types.StringValue("ipv4")})),
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(stringvalidator.OneOf("ipv4", "ipv6")),
				},
			},
			"listen_ranges": schema.SetAttribute{
				MarkdownDescription: "Enter one or multiple IP networks in CIDR notation. Accept connections from any peers in the specified prefix. Defaults to `[]`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"update_source":   optString("Physical IPv4 interface facing the peer, e.g. `wan`."),
			"next_hop_self":   optBool("Sets the local router as the next hop for routes advertised to the neighbor, commonly used in Route Reflector setups."),
			"default_route":   optBool("Enable sending of default routes to the peer group."),
			"prefix_list_in":  optString("ID of an `opnsense_quagga_bgp_prefixlist` to filter inbound prefixes from this neighbor."),
			"prefix_list_out": optString("ID of an `opnsense_quagga_bgp_prefixlist` to filter outbound prefixes sent to this neighbor."),
			"route_map_in":    optString("ID of an `opnsense_quagga_bgp_routemap` to apply to routes received from this neighbor."),
			"route_map_out":   optString("ID of an `opnsense_quagga_bgp_routemap` to apply to routes advertised to this neighbor."),
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the peer group.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertBGPPeerGroupSchemaToStruct(d *bgpPeerGroupResourceModel) (*quagga.BGPPeerGroup, error) {
	return &quagga.BGPPeerGroup{
		Enabled:          tools.BoolToString(d.Enabled.ValueBool()),
		Name:             d.Name.ValueString(),
		RemoteASMode:     api.SelectedMap(d.RemoteASMode.ValueString()),
		RemoteAS:         tools.Int64ToStringNegative(d.RemoteAS.ValueInt64()),
		Family:           api.SelectedMapList(tools.SetToStringSlice(d.Family)),
		ListenRanges:     api.SelectedMapList(tools.SetToStringSlice(d.ListenRanges)),
		UpdateSource:     api.SelectedMap(d.UpdateSource.ValueString()),
		NextHopSelf:      tools.BoolToString(d.NextHopSelf.ValueBool()),
		DefaultOriginate: tools.BoolToString(d.DefaultRoute.ValueBool()),
		PrefixListIn:     api.SelectedMap(d.PrefixListIn.ValueString()),
		PrefixListOut:    api.SelectedMap(d.PrefixListOut.ValueString()),
		RouteMapIn:       api.SelectedMap(d.RouteMapIn.ValueString()),
		RouteMapOut:      api.SelectedMap(d.RouteMapOut.ValueString()),
	}, nil
}

func convertBGPPeerGroupStructToSchema(d *quagga.BGPPeerGroup) (*bgpPeerGroupResourceModel, error) {
	return &bgpPeerGroupResourceModel{
		Enabled:       types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:          types.StringValue(d.Name),
		RemoteASMode:  types.StringValue(d.RemoteASMode.String()),
		RemoteAS:      types.Int64Value(tools.StringToInt64(d.RemoteAS)),
		Family:        tools.StringSliceToSet(d.Family),
		ListenRanges:  tools.StringSliceToSet(d.ListenRanges),
		UpdateSource:  types.StringValue(d.UpdateSource.String()),
		NextHopSelf:   types.BoolValue(tools.StringToBool(d.NextHopSelf)),
		DefaultRoute:  types.BoolValue(tools.StringToBool(d.DefaultOriginate)),
		PrefixListIn:  types.StringValue(d.PrefixListIn.String()),
		PrefixListOut: types.StringValue(d.PrefixListOut.String()),
		RouteMapIn:    types.StringValue(d.RouteMapIn.String()),
		RouteMapOut:   types.StringValue(d.RouteMapOut.String()),
	}, nil
}
