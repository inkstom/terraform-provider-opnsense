package postfix

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// headerCheckDefinition is opnsense_postfix_header_check.
var headerCheckDefinition = generic.Definition[postfix.HeaderCheck, headerCheckResourceModel]{
	ServiceName: "postfix",
	TypeName:    "header_check",

	ResourceSchema:   headerCheckResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(headerCheckResourceSchema(), "id"),

	FromModel: convertHeaderCheckSchemaToStruct,
	ToModel:   convertHeaderCheckStructToSchema,

	GetID: func(m *headerCheckResourceModel) types.String { return m.Id },
	SetID: func(m *headerCheckResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *postfix.HeaderCheck) (string, error) {
		return c.Postfix().AddHeaderCheck(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*postfix.HeaderCheck, error) {
		return c.Postfix().GetHeaderCheck(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *postfix.HeaderCheck) error {
		return c.Postfix().UpdateHeaderCheck(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Postfix().DeleteHeaderCheck(ctx, id)
	},
}
