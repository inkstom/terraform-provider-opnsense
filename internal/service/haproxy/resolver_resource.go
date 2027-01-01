package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// resolverDefinition is opnsense_haproxy_resolver.
var resolverDefinition = generic.Definition[haproxy.Resolver, resolverResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "resolver",

	ResourceSchema:   resolverResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(resolverResourceSchema(), "id"),

	FromModel: convertResolverSchemaToStruct,
	ToModel:   convertResolverStructToSchema,

	GetID: func(m *resolverResourceModel) types.String { return m.Id },
	SetID: func(m *resolverResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Resolver) (string, error) {
		return c.Haproxy().AddResolver(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Resolver, error) {
		return c.Haproxy().GetResolver(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Resolver) error {
		return c.Haproxy().UpdateResolver(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteResolver(ctx, id)
	},
}
