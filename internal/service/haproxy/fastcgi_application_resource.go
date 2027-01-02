package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// fastcgiApplicationDefinition is opnsense_haproxy_fastcgi_application.
var fastcgiApplicationDefinition = generic.Definition[haproxy.Fcgi, fastcgiApplicationResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "fastcgi_application",

	ResourceSchema:   fastcgiApplicationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(fastcgiApplicationResourceSchema(), "id"),

	FromModel: convertFastcgiApplicationSchemaToStruct,
	ToModel:   convertFastcgiApplicationStructToSchema,

	GetID: func(m *fastcgiApplicationResourceModel) types.String { return m.Id },
	SetID: func(m *fastcgiApplicationResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Fcgi) (string, error) {
		return c.Haproxy().AddFcgi(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Fcgi, error) {
		return c.Haproxy().GetFcgi(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Fcgi) error {
		return c.Haproxy().UpdateFcgi(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteFcgi(ctx, id)
	},
}
