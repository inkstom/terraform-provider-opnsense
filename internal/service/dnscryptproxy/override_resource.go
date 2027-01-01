package dnscryptproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// overrideDefinition is opnsense_dnscrypt_proxy_override.
var overrideDefinition = generic.Definition[dnscryptproxy.Cloak, overrideResourceModel]{
	ServiceName: "dnscrypt_proxy",
	TypeName:    "override",

	ResourceSchema:   overrideResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(overrideResourceSchema(), "id"),

	FromModel: convertOverrideSchemaToStruct,
	ToModel:   convertOverrideStructToSchema,

	GetID: func(m *overrideResourceModel) types.String { return m.Id },
	SetID: func(m *overrideResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnscryptproxy.Cloak) (string, error) {
		return c.Dnscryptproxy().AddCloak(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnscryptproxy.Cloak, error) {
		return c.Dnscryptproxy().GetCloak(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnscryptproxy.Cloak) error {
		return c.Dnscryptproxy().UpdateCloak(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnscryptproxy().DeleteCloak(ctx, id)
	},
}
