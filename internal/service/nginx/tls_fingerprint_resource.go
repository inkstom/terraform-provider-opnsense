package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// tlsFingerprintDefinition is opnsense_nginx_tls_fingerprint.
var tlsFingerprintDefinition = generic.Definition[nginx.TlsFingerprint, tlsFingerprintResourceModel]{
	ServiceName: "nginx",
	TypeName:    "tls_fingerprint",

	ResourceSchema:   tlsFingerprintResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(tlsFingerprintResourceSchema(), "id"),

	FromModel: convertTlsFingerprintSchemaToStruct,
	ToModel:   convertTlsFingerprintStructToSchema,

	GetID: func(m *tlsFingerprintResourceModel) types.String { return m.Id },
	SetID: func(m *tlsFingerprintResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.TlsFingerprint) (string, error) {
		return c.Nginx().AddTlsFingerprint(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.TlsFingerprint, error) {
		return c.Nginx().GetTlsFingerprint(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.TlsFingerprint) error {
		return c.Nginx().UpdateTlsFingerprint(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteTlsFingerprint(ctx, id)
	},
}
