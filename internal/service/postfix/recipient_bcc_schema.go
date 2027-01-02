package postfix

import (
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type recipientBccResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Address types.String `tfsdk:"address"`
	Bcc     types.String `tfsdk:"bcc"`

	Id types.String `tfsdk:"id"`
}

func recipientBccResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Postfix recipient BCC rule (Services > Postfix > Recipient BCC). Requires the `os-postfix` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.OptBool("This will enable or disable the BCC recipient setting.", true),
			"address": schema.StringAttribute{MarkdownDescription: "Set a pattern to match like user@example.com.", Required: true},
			"bcc":     schema.StringAttribute{MarkdownDescription: "Set here the recipient address to send the mail as BCC. Postfix takes one address per rule.", Required: true, Validators: []validator.String{oneAddress}},
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the recipient bcc.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertRecipientBccSchemaToStruct(d *recipientBccResourceModel) (*postfix.RecipientBcc, error) {
	return &postfix.RecipientBcc{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		From:    d.Address.ValueString(),
		To:      api.SelectedMapList{d.Bcc.ValueString()},
	}, nil
}

func convertRecipientBccStructToSchema(d *postfix.RecipientBcc) (*recipientBccResourceModel, error) {
	return &recipientBccResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Address: types.StringValue(d.From),
		Bcc:     types.StringValue(strings.Join(d.To, ",")),
	}, nil
}
