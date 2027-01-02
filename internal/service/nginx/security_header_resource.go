package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// securityHeaderDefinition is opnsense_nginx_security_header.
var securityHeaderDefinition = generic.Definition[nginx.SecurityHeader, securityHeaderResourceModel]{
	ServiceName: "nginx",
	TypeName:    "security_header",

	ResourceSchema:   securityHeaderResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(securityHeaderResourceSchema(), "id"),

	FromModel: convertSecurityHeaderSchemaToStruct,
	ToModel:   convertSecurityHeaderStructToSchema,

	GetID: func(m *securityHeaderResourceModel) types.String { return m.Id },
	SetID: func(m *securityHeaderResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.SecurityHeader) (string, error) {
		return c.Nginx().AddSecurityHeader(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.SecurityHeader, error) {
		return c.Nginx().GetSecurityHeader(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.SecurityHeader) error {
		return c.Nginx().UpdateSecurityHeader(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteSecurityHeader(ctx, id)
	},
}
