package dnscryptproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// serverDefinition is opnsense_dnscrypt_proxy_server.
var serverDefinition = generic.Definition[dnscryptproxy.Server, serverResourceModel]{
	ServiceName: "dnscrypt_proxy",
	TypeName:    "server",

	ResourceSchema:   serverResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(serverResourceSchema(), "id"),

	FromModel: convertServerSchemaToStruct,
	ToModel:   convertServerStructToSchema,

	GetID: func(m *serverResourceModel) types.String { return m.Id },
	SetID: func(m *serverResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnscryptproxy.Server) (string, error) {
		return c.Dnscryptproxy().AddServer(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnscryptproxy.Server, error) {
		return c.Dnscryptproxy().GetServer(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnscryptproxy.Server) error {
		return c.Dnscryptproxy().UpdateServer(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnscryptproxy().DeleteServer(ctx, id)
	},
}
