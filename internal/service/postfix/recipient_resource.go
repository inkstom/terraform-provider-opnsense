package postfix

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// recipientDefinition is opnsense_postfix_recipient.
var recipientDefinition = generic.Definition[postfix.Recipient, recipientResourceModel]{
	ServiceName: "postfix",
	TypeName:    "recipient",

	ResourceSchema:   recipientResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(recipientResourceSchema(), "id"),

	FromModel: convertRecipientSchemaToStruct,
	ToModel:   convertRecipientStructToSchema,

	GetID: func(m *recipientResourceModel) types.String { return m.Id },
	SetID: func(m *recipientResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *postfix.Recipient) (string, error) {
		return c.Postfix().AddRecipient(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*postfix.Recipient, error) {
		return c.Postfix().GetRecipient(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *postfix.Recipient) error {
		return c.Postfix().UpdateRecipient(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Postfix().DeleteRecipient(ctx, id)
	},
}
