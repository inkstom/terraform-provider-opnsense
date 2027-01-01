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

// ospfFRR2Note marks resources whose os-frr 1.x model differs (area IDs
// instead of UUIDs, no area ranges or prefix lists).
const ospfFRR2Note = " Requires the `os-frr` plugin 2.0 or later (OPNsense 26.7 and later)."

// ospfGroupedNote explains GroupedModelRelationField read-back.
const ospfGroupedNote = " OPNsense treats all entries with the same name as one list and reports the first entry's ID, so reference that one."

type ospfAreaResourceModel struct {
	Enabled       types.Bool   `tfsdk:"enabled"`
	AreaID        types.String `tfsdk:"area_id"`
	Type          types.String `tfsdk:"type"`
	Ranges        types.Set    `tfsdk:"ranges"`
	PrefixListIn  types.String `tfsdk:"prefix_list_in"`
	PrefixListOut types.String `tfsdk:"prefix_list_out"`

	Id types.String `tfsdk:"id"`
}

func ospfAreaResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure OSPF areas (Routing > OSPF > Areas)." + ospfFRR2Note,
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this area. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"area_id": schema.StringAttribute{
				MarkdownDescription: "Enter the area ID in dotted format, for example 0.0.0.0 for the Backbone Area. The Backbone Area connects other areas and supports inter-area communication, while additional areas, for example 0.0.0.1, segment the network logically to limit routing updates.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Select area behavior: `\"\"` (normal), `stub`, `stub no-summary`, `nssa` or `nssa no-summary`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators: []validator.String{
					stringvalidator.OneOf("", "stub", "stub no-summary", "nssa", "nssa no-summary"),
				},
			},
			"ranges": schema.SetAttribute{
				MarkdownDescription: "Summarizes multiple networks in the specified area, consolidating multiple networks into a single summarized route like 192.168.0.0/23. Defaults to `[]`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"prefix_list_in": schema.StringAttribute{
				MarkdownDescription: "ID of an `opnsense_quagga_ospf_prefixlist` that filters inbound route advertisements." + ospfGroupedNote + " Defaults to `\"\"` (none).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"prefix_list_out": schema.StringAttribute{
				MarkdownDescription: "ID of an `opnsense_quagga_ospf_prefixlist` that filters outbound route advertisements." + ospfGroupedNote + " Defaults to `\"\"` (none).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the area.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertOSPFAreaSchemaToStruct(d *ospfAreaResourceModel) (*quagga.OSPFArea, error) {
	return &quagga.OSPFArea{
		Enabled:             tools.BoolToString(d.Enabled.ValueBool()),
		AreaID:              d.AreaID.ValueString(),
		Type:                api.SelectedMap(d.Type.ValueString()),
		Ranges:              tools.SetToStringSlice(d.Ranges),
		LinkedPrefixListIn:  api.SelectedMap(d.PrefixListIn.ValueString()),
		LinkedPrefixListOut: api.SelectedMap(d.PrefixListOut.ValueString()),
	}, nil
}

func convertOSPFAreaStructToSchema(d *quagga.OSPFArea) (*ospfAreaResourceModel, error) {
	return &ospfAreaResourceModel{
		Enabled:       types.BoolValue(tools.StringToBool(d.Enabled)),
		AreaID:        types.StringValue(d.AreaID),
		Type:          types.StringValue(d.Type.String()),
		Ranges:        tools.StringSliceToSet(d.Ranges),
		PrefixListIn:  types.StringValue(d.LinkedPrefixListIn.String()),
		PrefixListOut: types.StringValue(d.LinkedPrefixListOut.String()),
	}, nil
}
