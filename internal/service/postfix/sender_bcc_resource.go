package postfix

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/opnsense-go/pkg/postfix"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// senderBccDefinition is opnsense_postfix_sender_bcc.
var senderBccDefinition = generic.Definition[postfix.SenderBcc, senderBccResourceModel]{
	ServiceName: "postfix",
	TypeName:    "sender_bcc",

	ResourceSchema:   senderBccResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(senderBccResourceSchema(), "id"),

	FromModel: convertSenderBccSchemaToStruct,
	ToModel:   convertSenderBccStructToSchema,

	GetID: func(m *senderBccResourceModel) types.String { return m.Id },
	SetID: func(m *senderBccResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *postfix.SenderBcc) (string, error) {
		return c.Postfix().AddSenderBcc(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*postfix.SenderBcc, error) {
		return c.Postfix().GetSenderBcc(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *postfix.SenderBcc) error {
		return c.Postfix().UpdateSenderBcc(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Postfix().DeleteSenderBcc(ctx, id)
	},
}
