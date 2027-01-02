package quagga

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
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

type ospf6AreaResourceModel struct {
	Enabled       types.Bool   `tfsdk:"enabled"`
	AreaID        types.String `tfsdk:"area_id"`
	Type          types.String `tfsdk:"type"`
	Ranges        types.Set    `tfsdk:"ranges"`
	PrefixListIn  types.String `tfsdk:"prefix_list_in"`
	PrefixListOut types.String `tfsdk:"prefix_list_out"`

	Id types.String `tfsdk:"id"`
}

func ospf6AreaResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An OSPFv3 area (Routing > OSPFv3 > Areas)." + ospfFRR2Note + " os-frr 1.x has no OSPFv3 areas.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this area. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"area_id": schema.StringAttribute{
				MarkdownDescription: "Enter the area ID in dotted format, for example 0.0.0.0 for the Backbone Area. The Backbone Area connects " +
					"other areas and supports inter-area communication, while additional areas, for example 0.0.0.1, segment the network " +
					"logically to limit routing updates.",
				Required: true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Select area behavior: `normal`, `nssa` or `nssa no-summary`. Defaults to `\"normal\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("normal"),
				Validators:          []validator.String{stringvalidator.OneOf("normal", "nssa", "nssa no-summary")},
			},
			"ranges": schema.SetAttribute{
				MarkdownDescription: "Summarizes multiple networks in the specified area, consolidating multiple networks into a single " +
					"summarized route like fe80:1234::/56. Defaults to `[]`.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Default:     setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"prefix_list_in": schema.StringAttribute{
				MarkdownDescription: "ID of an `opnsense_quagga_ospf6_prefixlist` that filters inbound route advertisements." +
					ospfGroupedNote + " Defaults to `\"\"` (none).",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(""),
			},
			"prefix_list_out": schema.StringAttribute{
				MarkdownDescription: "ID of an `opnsense_quagga_ospf6_prefixlist` that filters outbound route advertisements." +
					ospfGroupedNote + " Defaults to `\"\"` (none).",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the area.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPF6AreaSchemaToStruct(d *ospf6AreaResourceModel) (*quagga.OSPF6Area, error) {
	areaType := d.Type.ValueString()
	if areaType == "normal" { // OPNsense's blank option
		areaType = ""
	}
	return &quagga.OSPF6Area{
		Enabled:             tools.BoolToString(d.Enabled.ValueBool()),
		AreaID:              d.AreaID.ValueString(),
		Type:                api.SelectedMap(areaType),
		Ranges:              api.SelectedMapList(tools.SetToStringSlice(d.Ranges)),
		LinkedPrefixListIn:  api.SelectedMap(d.PrefixListIn.ValueString()),
		LinkedPrefixListOut: api.SelectedMap(d.PrefixListOut.ValueString()),
	}, nil
}

func convertOSPF6AreaStructToSchema(d *quagga.OSPF6Area) (*ospf6AreaResourceModel, error) {
	areaType := d.Type.String()
	if areaType == "" {
		areaType = "normal"
	}
	return &ospf6AreaResourceModel{
		Enabled:       types.BoolValue(tools.StringToBool(d.Enabled)),
		AreaID:        types.StringValue(d.AreaID),
		Type:          types.StringValue(areaType),
		Ranges:        tools.StringSliceToSet(d.Ranges),
		PrefixListIn:  types.StringValue(d.LinkedPrefixListIn.String()),
		PrefixListOut: types.StringValue(d.LinkedPrefixListOut.String()),
	}, nil
}
