package acmeclient

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/acmeclient"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// validationDefinition is opnsense_acmeclient_validation.
var validationDefinition = generic.Definition[acmeclient.Validation, validationResourceModel]{
	ServiceName: "acmeclient",
	TypeName:    "validation",

	ResourceSchema:   validationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(validationResourceSchema(), "id"),

	FromModel: convertValidationSchemaToStruct,
	ToModel:   convertValidationStructToSchema,

	GetID: func(m *validationResourceModel) types.String { return m.Id },
	SetID: func(m *validationResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *acmeclient.Validation) (string, error) {
		return c.Acmeclient().AddValidation(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*acmeclient.Validation, error) {
		return c.Acmeclient().GetValidation(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *acmeclient.Validation) error {
		return c.Acmeclient().UpdateValidation(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Acmeclient().DeleteValidation(ctx, id)
	},
}
