package postfix

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type addressRewriteResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	From    types.String `tfsdk:"from"`
	To      types.Set    `tfsdk:"to"`

	Id types.String `tfsdk:"id"`
}

func addressRewriteResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Postfix address rewriting rule, rendered as a virtual alias map (Services > Postfix > Address Rewriting). Requires the `os-postfix` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.OptBool("This will enable or disable the address rewriting setting.", true),
			"from":    schema.StringAttribute{MarkdownDescription: "Set a pattern to match like user@example.com or @example.com.", Required: true},
			"to":      schema.SetAttribute{MarkdownDescription: "Set here how to rewrite the Rewrite From pattern.", ElementType: types.StringType, Required: true, Validators: []validator.Set{setvalidator.SizeAtLeast(1)}},
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the address rewrite.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertAddressRewriteSchemaToStruct(d *addressRewriteResourceModel) (*postfix.Address, error) {
	return &postfix.Address{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		From:    d.From.ValueString(),
		To:      api.SelectedMapList(tools.SetToStringSlice(d.To)),
	}, nil
}

func convertAddressRewriteStructToSchema(d *postfix.Address) (*addressRewriteResourceModel, error) {
	return &addressRewriteResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		From:    types.StringValue(d.From),
		To:      tools.StringSliceToSet(d.To),
	}, nil
}
