package postfix

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// domainDefinition is opnsense_postfix_domain.
var domainDefinition = generic.Definition[postfix.Domain, domainResourceModel]{
	ServiceName: "postfix",
	TypeName:    "domain",

	ResourceSchema:   domainResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(domainResourceSchema(), "id"),

	FromModel: convertDomainSchemaToStruct,
	ToModel:   convertDomainStructToSchema,

	GetID: func(m *domainResourceModel) types.String { return m.Id },
	SetID: func(m *domainResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *postfix.Domain) (string, error) {
		return c.Postfix().AddDomain(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*postfix.Domain, error) {
		return c.Postfix().GetDomain(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *postfix.Domain) error {
		return c.Postfix().UpdateDomain(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Postfix().DeleteDomain(ctx, id)
	},
}
