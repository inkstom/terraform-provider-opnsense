package postfix

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const antispamID = "postfix_antispam"

type antispamResourceModel struct {
	RspamdEnabled       types.Bool   `tfsdk:"rspamd_enabled"`
	MilterDefaultAction types.String `tfsdk:"milter_default_action"`

	Id types.String `tfsdk:"id"`
}

func antispamResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Postfix antispam settings (Services > Postfix > General > Antispam). Rspamd itself comes from the `os-rspamd` plugin. Requires the `os-postfix` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"postfix_antispam\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"rspamd_enabled":        tools.KeepBool("This will allow Postfix to connect to rspamd via milter protocol."),
			"milter_default_action": tools.KeepString("What Postfix will do when Rspamd becomes temporarily unavailable. One of `accept`, `tempfail`.", stringvalidator.OneOf("accept", "tempfail")),
			"id":                    schema.StringAttribute{Computed: true, MarkdownDescription: "Always `postfix_antispam`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertAntispamSchemaToStruct(d *antispamResourceModel) (*postfix.Antispam, error) {
	return &postfix.Antispam{
		EnableRspamd:  tools.BoolToString(d.RspamdEnabled.ValueBool()),
		DefaultAction: api.SelectedMap(d.MilterDefaultAction.ValueString()),
	}, nil
}

func convertAntispamStructToSchema(d *postfix.Antispam) (*antispamResourceModel, error) {
	return &antispamResourceModel{
		RspamdEnabled:       types.BoolValue(tools.StringToBool(d.EnableRspamd)),
		MilterDefaultAction: types.StringValue(string(d.DefaultAction)),
		Id:                  types.StringValue(antispamID),
	}, nil
}
