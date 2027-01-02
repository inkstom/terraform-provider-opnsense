package postfix

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// senderCanonicalDefinition is opnsense_postfix_sender_canonical.
var senderCanonicalDefinition = generic.Definition[postfix.SenderCanonical, senderCanonicalResourceModel]{
	ServiceName: "postfix",
	TypeName:    "sender_canonical",

	ResourceSchema:   senderCanonicalResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(senderCanonicalResourceSchema(), "id"),

	FromModel: convertSenderCanonicalSchemaToStruct,
	ToModel:   convertSenderCanonicalStructToSchema,

	GetID: func(m *senderCanonicalResourceModel) types.String { return m.Id },
	SetID: func(m *senderCanonicalResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *postfix.SenderCanonical) (string, error) {
		return c.Postfix().AddSenderCanonical(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*postfix.SenderCanonical, error) {
		return c.Postfix().GetSenderCanonical(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *postfix.SenderCanonical) error {
		return c.Postfix().UpdateSenderCanonical(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Postfix().DeleteSenderCanonical(ctx, id)
	},
}
