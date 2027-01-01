package haproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// luaScriptDefinition is opnsense_haproxy_lua_script, resource and data source.
var luaScriptDefinition = generic.Definition[haproxy.Lua, luaScriptResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "lua_script",

	ResourceSchema:   luaScriptResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(luaScriptResourceSchema(), "id"),

	FromModel: convertLuaScriptSchemaToStruct,
	ToModel:   convertLuaScriptStructToSchema,

	GetID: func(m *luaScriptResourceModel) types.String { return m.Id },
	SetID: func(m *luaScriptResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *haproxy.Lua) (string, error) {
		return c.Haproxy().AddLua(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*haproxy.Lua, error) {
		return c.Haproxy().GetLua(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *haproxy.Lua) error {
		return c.Haproxy().UpdateLua(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Haproxy().DeleteLua(ctx, id)
	},
}
