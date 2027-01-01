package tailscale

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type subnetResourceModel struct {
	Subnet      types.String `tfsdk:"subnet"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func subnetResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A subnet Tailscale advertises to the tailnet (VPN > Tailscale > Settings > Advertised Routes). Requires the `os-tailscale` plugin. " +
			"Routes are advertised only while Tailscale is enabled, and the tailnet admin still has to approve them.",
		Attributes: map[string]schema.Attribute{
			"subnet": schema.StringAttribute{
				MarkdownDescription: "Local subnet to route to your tailnet in CIDR notation (e.g. 192.168.1.0/24).",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "You may enter a description here for your reference (not parsed). Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the subnet.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

// subnetDefinition is opnsense_tailscale_subnet.
var subnetDefinition = generic.Definition[tailscale.Subnet, subnetResourceModel]{
	ServiceName: "tailscale",
	TypeName:    "subnet",

	ResourceSchema:   subnetResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(subnetResourceSchema(), "id"),

	FromModel: func(d *subnetResourceModel) (*tailscale.Subnet, error) {
		return &tailscale.Subnet{Subnet: d.Subnet.ValueString(), Description: d.Description.ValueString()}, nil
	},
	ToModel: func(d *tailscale.Subnet) (*subnetResourceModel, error) {
		return &subnetResourceModel{Subnet: types.StringValue(d.Subnet), Description: types.StringValue(d.Description)}, nil
	},

	GetID: func(m *subnetResourceModel) types.String { return m.Id },
	SetID: func(m *subnetResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *tailscale.Subnet) (string, error) {
		return c.Tailscale().AddSubnet(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*tailscale.Subnet, error) {
		return c.Tailscale().GetSubnet(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *tailscale.Subnet) error {
		return c.Tailscale().UpdateSubnet(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Tailscale().DeleteSubnet(ctx, id)
	},
}
