package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// userDefinition is opnsense_haproxy_user, resource and data source.
var userDefinition = generic.Definition[haproxy.User, userResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "user",

	ResourceSchema:   userResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(userResourceSchema(), "id"),

	FromModel: convertUserSchemaToStruct,
	ToModel:   convertUserStructToSchema,

	GetID: func(m *userResourceModel) types.String { return m.Id },
	SetID: func(m *userResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.User) (string, error) {
		return c.Haproxy().AddUser(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.User, error) {
		return c.Haproxy().GetUser(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.User) error {
		return c.Haproxy().UpdateUser(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteUser(ctx, id)
	},
}
