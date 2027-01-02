package telegraf

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/telegraf"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type tagResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Name    types.String `tfsdk:"name"`
	Value   types.String `tfsdk:"value"`

	Id types.String `tfsdk:"id"`
}

func tagResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A global Telegraf tag added to every metric (Services > Telegraf > General > Tags). Requires the `os-telegraf` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.OptBool("This will enable or disable the key mapping.", true),
			"name":    schema.StringAttribute{MarkdownDescription: "Set the name of this mapping.", Required: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z._\-]{1,128}$`), "must be 1 to 128 characters of 0-9a-zA-Z._-")}},
			"value":   schema.StringAttribute{MarkdownDescription: "Set the value of the defined key.", Required: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z._\-]{1,128}$`), "must be 1 to 128 characters of 0-9a-zA-Z._-")}},
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the tag.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertTagSchemaToStruct(d *tagResourceModel) (*telegraf.Key, error) {
	return &telegraf.Key{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		Name:    d.Name.ValueString(),
		Value:   d.Value.ValueString(),
	}, nil
}

func convertTagStructToSchema(d *telegraf.Key) (*tagResourceModel, error) {
	return &tagResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:    types.StringValue(d.Name),
		Value:   types.StringValue(d.Value),
	}, nil
}
