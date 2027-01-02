package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// healthCheckDefinition is opnsense_haproxy_health_check, resource and data source.
var healthCheckDefinition = generic.Definition[haproxy.Healthcheck, healthCheckResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "health_check",

	ResourceSchema:   healthCheckResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(healthCheckResourceSchema(), "id"),

	FromModel: convertHealthCheckSchemaToStruct,
	ToModel:   convertHealthCheckStructToSchema,

	GetID: func(m *healthCheckResourceModel) types.String { return m.Id },
	SetID: func(m *healthCheckResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Healthcheck) (string, error) {
		return c.Haproxy().AddHealthcheck(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Healthcheck, error) {
		return c.Haproxy().GetHealthcheck(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Healthcheck) error {
		return c.Haproxy().UpdateHealthcheck(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteHealthcheck(ctx, id)
	},
}
