package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// mailerDefinition is opnsense_haproxy_mailer.
var mailerDefinition = generic.Definition[haproxy.Mailer, mailerResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "mailer",

	ResourceSchema:   mailerResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(mailerResourceSchema(), "id"),

	FromModel: convertMailerSchemaToStruct,
	ToModel:   convertMailerStructToSchema,

	GetID: func(m *mailerResourceModel) types.String { return m.Id },
	SetID: func(m *mailerResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Mailer) (string, error) {
		return c.Haproxy().AddMailer(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Mailer, error) {
		return c.Haproxy().GetMailer(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Mailer) error {
		return c.Haproxy().UpdateMailer(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteMailer(ctx, id)
	},
}
