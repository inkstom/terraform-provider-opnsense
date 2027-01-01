package telegraf

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/telegraf"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// tagDefinition is opnsense_telegraf_tag.
var tagDefinition = generic.Definition[telegraf.Key, tagResourceModel]{
	ServiceName: "telegraf",
	TypeName:    "tag",

	ResourceSchema:   tagResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(tagResourceSchema(), "id"),

	FromModel: convertTagSchemaToStruct,
	ToModel:   convertTagStructToSchema,

	GetID: func(m *tagResourceModel) types.String { return m.Id },
	SetID: func(m *tagResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *telegraf.Key) (string, error) {
		return c.Telegraf().AddKey(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*telegraf.Key, error) {
		return c.Telegraf().GetKey(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *telegraf.Key) error {
		return c.Telegraf().UpdateKey(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Telegraf().DeleteKey(ctx, id)
	},
}
