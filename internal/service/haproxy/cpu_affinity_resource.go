package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// cpuAffinityDefinition is opnsense_haproxy_cpu_affinity.
var cpuAffinityDefinition = generic.Definition[haproxy.Cpu, cpuAffinityResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "cpu_affinity",

	ResourceSchema:   cpuAffinityResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(cpuAffinityResourceSchema(), "id"),

	FromModel: convertCpuAffinitySchemaToStruct,
	ToModel:   convertCpuAffinityStructToSchema,

	GetID: func(m *cpuAffinityResourceModel) types.String { return m.Id },
	SetID: func(m *cpuAffinityResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Cpu) (string, error) {
		return c.Haproxy().AddCpu(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Cpu, error) {
		return c.Haproxy().GetCpu(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Cpu) error {
		return c.Haproxy().UpdateCpu(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteCpu(ctx, id)
	},
}
