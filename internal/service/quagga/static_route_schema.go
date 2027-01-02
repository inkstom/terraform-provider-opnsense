package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type staticRouteResourceModel struct {
	Enabled   types.Bool   `tfsdk:"enabled"`
	Network   types.String `tfsdk:"network"`
	Gateway   types.String `tfsdk:"gateway"`
	Interface types.String `tfsdk:"interface"`
	BFD       types.Bool   `tfsdk:"bfd"`

	Id types.String `tfsdk:"id"`
}

func staticRouteResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A static route managed by FRR staticd (Routing > Static > Routes), not the system routing table (see `opnsense_route` for that). " +
			"Requires the `os-frr` plugin; staticd only runs while `opnsense_quagga_static` and `opnsense_quagga_settings` are enabled.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this route. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"network": schema.StringAttribute{
				MarkdownDescription: "Defines the target for the static route, in CIDR notation.",
				Required:            true,
			},
			"gateway": schema.StringAttribute{
				MarkdownDescription: "Optional gateway IP address for this route; it must match the IP protocol of `network`. Either `gateway` or `interface` is required. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Select an interface where this settings apply to, e.g. `wan`. Either `gateway` or `interface` is required. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"bfd": schema.BoolAttribute{
				MarkdownDescription: "Mark the route as dependent on the BFD neighbor session with the next hop. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the route.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertStaticRouteSchemaToStruct(d *staticRouteResourceModel) (*quagga.StaticRoute, error) {
	return &quagga.StaticRoute{
		Enabled:       tools.BoolToString(d.Enabled.ValueBool()),
		Network:       d.Network.ValueString(),
		Gateway:       d.Gateway.ValueString(),
		InterfaceName: api.SelectedMap(d.Interface.ValueString()),
		BFD:           tools.BoolToString(d.BFD.ValueBool()),
	}, nil
}

func convertStaticRouteStructToSchema(d *quagga.StaticRoute) (*staticRouteResourceModel, error) {
	return &staticRouteResourceModel{
		Enabled:   types.BoolValue(tools.StringToBool(d.Enabled)),
		Network:   types.StringValue(d.Network),
		Gateway:   types.StringValue(d.Gateway),
		Interface: types.StringValue(d.InterfaceName.String()),
		BFD:       types.BoolValue(tools.StringToBool(d.BFD)),
	}, nil
}
