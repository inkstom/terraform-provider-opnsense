package postfix

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type headerCheckResourceModel struct {
	Enabled    types.Bool   `tfsdk:"enabled"`
	Expression types.String `tfsdk:"expression"`
	Filter     types.String `tfsdk:"filter"`

	Id types.String `tfsdk:"id"`
}

func headerCheckResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Postfix header check (Services > Postfix > Header Checks). Requires the `os-postfix` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":    tools.OptBool("This will enable or disable the header_check rule.", true),
			"expression": schema.StringAttribute{MarkdownDescription: "Set a regexp (POSIX regular expression) and an action to process, like `/^\\s*User-Agent/ IGNORE`. Note: the regexp is not validated by OPNsense. Please test it carefully.", Required: true},
			"filter":     schema.StringAttribute{MarkdownDescription: "Set when the header_check should be processed (see the [Postfix manual about header_checks(5)](http://www.postfix.org/header_checks.5.html)). One of `WHILE_DELIVERING`, `WHILE_RECEIVING`.", Required: true, Validators: []validator.String{stringvalidator.OneOf("WHILE_DELIVERING", "WHILE_RECEIVING")}},
			"id":         schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the header check.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertHeaderCheckSchemaToStruct(d *headerCheckResourceModel) (*postfix.HeaderCheck, error) {
	return &postfix.HeaderCheck{
		Enabled:    tools.BoolToString(d.Enabled.ValueBool()),
		Expression: d.Expression.ValueString(),
		Filter:     api.SelectedMap(d.Filter.ValueString()),
	}, nil
}

func convertHeaderCheckStructToSchema(d *postfix.HeaderCheck) (*headerCheckResourceModel, error) {
	return &headerCheckResourceModel{
		Enabled:    types.BoolValue(tools.StringToBool(d.Enabled)),
		Expression: types.StringValue(d.Expression),
		Filter:     types.StringValue(string(d.Filter)),
	}, nil
}
