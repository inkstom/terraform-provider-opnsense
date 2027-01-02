package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// groupDefinition is opnsense_haproxy_group, resource and data source.
var groupDefinition = generic.Definition[haproxy.Group, groupResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "group",

	ResourceSchema:   groupResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(groupResourceSchema(), "id"),

	FromModel: convertGroupSchemaToStruct,
	ToModel:   convertGroupStructToSchema,

	GetID: func(m *groupResourceModel) types.String { return m.Id },
	SetID: func(m *groupResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Group) (string, error) {
		return c.Haproxy().AddGroup(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Group, error) {
		return c.Haproxy().GetGroup(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Group) error {
		return c.Haproxy().UpdateGroup(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteGroup(ctx, id)
	},
}
