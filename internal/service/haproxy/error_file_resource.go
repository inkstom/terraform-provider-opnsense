package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// errorFileDefinition is opnsense_haproxy_error_file, resource and data source.
var errorFileDefinition = generic.Definition[haproxy.Errorfile, errorFileResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "error_file",

	ResourceSchema:   errorFileResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(errorFileResourceSchema(), "id"),

	FromModel: convertErrorFileSchemaToStruct,
	ToModel:   convertErrorFileStructToSchema,

	GetID: func(m *errorFileResourceModel) types.String { return m.Id },
	SetID: func(m *errorFileResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Errorfile) (string, error) {
		return c.Haproxy().AddErrorfile(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Errorfile, error) {
		return c.Haproxy().GetErrorfile(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Errorfile) error {
		return c.Haproxy().UpdateErrorfile(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteErrorfile(ctx, id)
	},
}
