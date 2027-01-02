package postfix

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// senderDefinition is opnsense_postfix_sender.
var senderDefinition = generic.Definition[postfix.Sender, senderResourceModel]{
	ServiceName: "postfix",
	TypeName:    "sender",

	ResourceSchema:   senderResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(senderResourceSchema(), "id"),

	FromModel: convertSenderSchemaToStruct,
	ToModel:   convertSenderStructToSchema,

	GetID: func(m *senderResourceModel) types.String { return m.Id },
	SetID: func(m *senderResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *postfix.Sender) (string, error) {
		return c.Postfix().AddSender(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*postfix.Sender, error) {
		return c.Postfix().GetSender(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *postfix.Sender) error {
		return c.Postfix().UpdateSender(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Postfix().DeleteSender(ctx, id)
	},
}
