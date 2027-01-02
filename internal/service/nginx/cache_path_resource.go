package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// cachePathDefinition is opnsense_nginx_cache_path.
var cachePathDefinition = generic.Definition[nginx.CachePath, cachePathResourceModel]{
	ServiceName: "nginx",
	TypeName:    "cache_path",

	ResourceSchema:   cachePathResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(cachePathResourceSchema(), "id"),

	FromModel: convertCachePathSchemaToStruct,
	ToModel:   convertCachePathStructToSchema,

	GetID: func(m *cachePathResourceModel) types.String { return m.Id },
	SetID: func(m *cachePathResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.CachePath) (string, error) {
		return c.Nginx().AddCachePath(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.CachePath, error) {
		return c.Nginx().GetCachePath(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.CachePath) error {
		return c.Nginx().UpdateCachePath(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteCachePath(ctx, id)
	},
}
