package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// syslogTargetDefinition is opnsense_nginx_syslog_target.
var syslogTargetDefinition = generic.Definition[nginx.SyslogTarget, syslogTargetResourceModel]{
	ServiceName: "nginx",
	TypeName:    "syslog_target",

	ResourceSchema:   syslogTargetResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(syslogTargetResourceSchema(), "id"),

	FromModel: convertSyslogTargetSchemaToStruct,
	ToModel:   convertSyslogTargetStructToSchema,

	GetID: func(m *syslogTargetResourceModel) types.String { return m.Id },
	SetID: func(m *syslogTargetResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.SyslogTarget) (string, error) {
		return c.Nginx().AddSyslogTarget(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.SyslogTarget, error) {
		return c.Nginx().GetSyslogTarget(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.SyslogTarget) error {
		return c.Nginx().UpdateSyslogTarget(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteSyslogTarget(ctx, id)
	},
}
