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

type senderBccResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Address types.String `tfsdk:"address"`
	Bcc     types.String `tfsdk:"bcc"`

	Id types.String `tfsdk:"id"`
}

func senderBccResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Postfix sender BCC rule (Services > Postfix > Sender BCC). Requires the `os-postfix` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.OptBool("This will enable or disable the BCC sender setting.", true),
			"address": schema.StringAttribute{MarkdownDescription: "Set a pattern to match like user@example.com.", Required: true},
			"bcc":     schema.StringAttribute{MarkdownDescription: "Set here the recipient address to send the mail as BCC. Postfix takes one address per rule.", Required: true, Validators: []validator.String{oneAddress}},
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the sender bcc.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSenderBccSchemaToStruct(d *senderBccResourceModel) (*postfix.SenderBcc, error) {
	return &postfix.SenderBcc{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		From:    d.Address.ValueString(),
		To:      api.SelectedMapList{d.Bcc.ValueString()},
	}, nil
}

func convertSenderBccStructToSchema(d *postfix.SenderBcc) (*senderBccResourceModel, error) {
	return &senderBccResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Address: types.StringValue(d.From),
		Bcc:     types.StringValue(strings.Join(d.To, ",")),
	}, nil
}
