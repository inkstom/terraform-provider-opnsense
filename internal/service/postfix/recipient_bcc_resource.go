package postfix

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// recipientBccDefinition is opnsense_postfix_recipient_bcc.
var recipientBccDefinition = generic.Definition[postfix.RecipientBcc, recipientBccResourceModel]{
	ServiceName: "postfix",
	TypeName:    "recipient_bcc",

	ResourceSchema:   recipientBccResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(recipientBccResourceSchema(), "id"),

	FromModel: convertRecipientBccSchemaToStruct,
	ToModel:   convertRecipientBccStructToSchema,

	GetID: func(m *recipientBccResourceModel) types.String { return m.Id },
	SetID: func(m *recipientBccResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *postfix.RecipientBcc) (string, error) {
		return c.Postfix().AddRecipientBcc(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*postfix.RecipientBcc, error) {
		return c.Postfix().GetRecipientBcc(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *postfix.RecipientBcc) error {
		return c.Postfix().UpdateRecipientBcc(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Postfix().DeleteRecipientBcc(ctx, id)
	},
}
