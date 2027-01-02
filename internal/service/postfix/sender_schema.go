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

type senderResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Address types.String `tfsdk:"address"`
	Action  types.String `tfsdk:"action"`

	Id types.String `tfsdk:"id"`
}

func senderResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Postfix sender access rule (Services > Postfix > Senders). Requires the `os-postfix` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.OptBool("This will enable or disable the sender address to match for.", true),
			"address": schema.StringAttribute{MarkdownDescription: "Set the sender address to match.", Required: true},
			"action":  schema.StringAttribute{MarkdownDescription: "Set the action for this address. One of `OK`, `REJECT`.", Required: true, Validators: []validator.String{stringvalidator.OneOf("OK", "REJECT")}},
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the sender.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSenderSchemaToStruct(d *senderResourceModel) (*postfix.Sender, error) {
	return &postfix.Sender{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		Address: d.Address.ValueString(),
		Action:  api.SelectedMap(d.Action.ValueString()),
	}, nil
}

func convertSenderStructToSchema(d *postfix.Sender) (*senderResourceModel, error) {
	return &senderResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Address: types.StringValue(d.Address),
		Action:  types.StringValue(string(d.Action)),
	}, nil
}
