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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ospf6PrefixListResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Name    types.String `tfsdk:"name"`
	Number  types.Int64  `tfsdk:"number"`
	Action  types.String `tfsdk:"action"`
	Network types.String `tfsdk:"network"`

	Id types.String `tfsdk:"id"`
}

func ospf6PrefixListResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An OSPFv3 prefix list entry (Routing > OSPFv3 > Prefix Lists). Requires the `os-frr` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this prefix list entry. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of your Prefix-List. If there should be multiple entries for the same prefix list, give them all the same name.",
				Required:            true,
			},
			"number": schema.Int64Attribute{
				MarkdownDescription: "The ACL sequence number (10-99).",
				Required:            true,
				Validators:          []validator.Int64{int64validator.Between(10, 99)},
			},
			"action": schema.StringAttribute{
				MarkdownDescription: "Set permit for match or deny to negate the rule. Defaults to `\"permit\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("permit"),
				Validators:          []validator.String{stringvalidator.OneOf("permit", "deny")},
			},
			"network": schema.StringAttribute{
				MarkdownDescription: "The network pattern you want to match, e.g. `2001:db8::/32` (optionally followed by `ge`/`le` lengths; not validated by OPNsense).",
				Required:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the prefix list entry.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPF6PrefixListSchemaToStruct(d *ospf6PrefixListResourceModel) (*quagga.OSPF6PrefixList, error) {
	return &quagga.OSPF6PrefixList{
		Enabled:        tools.BoolToString(d.Enabled.ValueBool()),
		Name:           d.Name.ValueString(),
		SequenceNumber: tools.Int64ToString(d.Number.ValueInt64()),
		Action:         api.SelectedMap(d.Action.ValueString()),
		Network:        d.Network.ValueString(),
	}, nil
}

func convertOSPF6PrefixListStructToSchema(d *quagga.OSPF6PrefixList) (*ospf6PrefixListResourceModel, error) {
	return &ospf6PrefixListResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:    types.StringValue(d.Name),
		Number:  types.Int64Value(tools.StringToInt64(d.SequenceNumber)),
		Action:  types.StringValue(d.Action.String()),
		Network: types.StringValue(d.Network),
	}, nil
}
