package freeradius

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type avpairResourceModel struct {
	Enabled  types.Bool   `tfsdk:"enabled"`
	Name     types.String `tfsdk:"name"`
	Operator types.String `tfsdk:"operator"`
	Value    types.String `tfsdk:"value"`

	Id types.String `tfsdk:"id"`
}

func avpairResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A RADIUS attribute-value pair that `opnsense_freeradius_user` can send (Services > FreeRADIUS > Users > AVPairs). Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":  tools.OptBool("This will enable or disable the AVPair.", true),
			"name":     schema.StringAttribute{MarkdownDescription: "Set the name for this AVPair.", Required: true},
			"operator": schema.StringAttribute{MarkdownDescription: "Usual operators here are `=` or `+=`.", Required: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[-+~=]{1,2}$`), "must be 1 or 2 of the characters -+~=")}},
			"value":    schema.StringAttribute{MarkdownDescription: "Set the value for this AVPair.", Required: true},
			"id":       schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the avpair.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertAvpairSchemaToStruct(d *avpairResourceModel) (*freeradius.Avpair, error) {
	return &freeradius.Avpair{
		Enabled:  tools.BoolToString(d.Enabled.ValueBool()),
		Name:     d.Name.ValueString(),
		Operator: d.Operator.ValueString(),
		Value:    d.Value.ValueString(),
	}, nil
}

func convertAvpairStructToSchema(d *freeradius.Avpair) (*avpairResourceModel, error) {
	return &avpairResourceModel{
		Enabled:  types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:     types.StringValue(d.Name),
		Operator: types.StringValue(d.Operator),
		Value:    types.StringValue(d.Value),
	}, nil
}
