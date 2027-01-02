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

type senderCanonicalResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	From    types.String `tfsdk:"from"`
	To      types.String `tfsdk:"to"`

	Id types.String `tfsdk:"id"`
}

func senderCanonicalResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Postfix sender canonical rewriting rule (Services > Postfix > Sender Canonical Rewriting). Requires the `os-postfix` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.OptBool("This will enable or disable the sender canonical rewriting setting.", true),
			"from":    schema.StringAttribute{MarkdownDescription: "Set a pattern to match like user@example.com or @example.com.", Required: true},
			"to":      schema.StringAttribute{MarkdownDescription: "Set here how to rewrite the Rewrite From pattern. Postfix takes one address per rule.", Required: true, Validators: []validator.String{oneAddress}},
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the sender canonical.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSenderCanonicalSchemaToStruct(d *senderCanonicalResourceModel) (*postfix.SenderCanonical, error) {
	return &postfix.SenderCanonical{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		From:    d.From.ValueString(),
		To:      api.SelectedMapList{d.To.ValueString()},
	}, nil
}

func convertSenderCanonicalStructToSchema(d *postfix.SenderCanonical) (*senderCanonicalResourceModel, error) {
	return &senderCanonicalResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		From:    types.StringValue(d.From),
		To:      types.StringValue(strings.Join(d.To, ",")),
	}, nil
}
