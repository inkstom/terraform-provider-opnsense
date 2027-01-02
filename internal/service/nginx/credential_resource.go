package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// credentialDefinition is opnsense_nginx_credential.
var credentialDefinition = generic.Definition[nginx.Credential, credentialResourceModel]{
	ServiceName: "nginx",
	TypeName:    "credential",

	ResourceSchema:   credentialResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(credentialResourceSchema(), "id"),

	FromModel: convertCredentialSchemaToStruct,
	ToModel:   convertCredentialStructToSchema,

	GetID: func(m *credentialResourceModel) types.String { return m.Id },
	SetID: func(m *credentialResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.Credential) (string, error) {
		return c.Nginx().AddCredential(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.Credential, error) {
		return c.Nginx().GetCredential(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.Credential) error {
		return c.Nginx().UpdateCredential(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteCredential(ctx, id)
	},
}
