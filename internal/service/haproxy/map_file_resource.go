package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// mapFileDefinition is opnsense_haproxy_map_file, resource and data source.
var mapFileDefinition = generic.Definition[haproxy.Mapfile, mapFileResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "map_file",

	ResourceSchema:   mapFileResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(mapFileResourceSchema(), "id"),

	FromModel: convertMapFileSchemaToStruct,
	ToModel:   convertMapFileStructToSchema,

	GetID: func(m *mapFileResourceModel) types.String { return m.Id },
	SetID: func(m *mapFileResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Mapfile) (string, error) {
		return c.Haproxy().AddMapfile(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Mapfile, error) {
		return c.Haproxy().GetMapfile(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Mapfile) error {
		return c.Haproxy().UpdateMapfile(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteMapfile(ctx, id)
	},
}
