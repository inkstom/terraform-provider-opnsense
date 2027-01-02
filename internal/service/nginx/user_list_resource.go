package nginx

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/nginx"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// userListDefinition is opnsense_nginx_user_list.
var userListDefinition = generic.Definition[nginx.Userlist, userListResourceModel]{
	ServiceName: "nginx",
	TypeName:    "user_list",

	ResourceSchema:   userListResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(userListResourceSchema(), "id"),

	FromModel: convertUserListSchemaToStruct,
	ToModel:   convertUserListStructToSchema,

	GetID: func(m *userListResourceModel) types.String { return m.Id },
	SetID: func(m *userListResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.Userlist) (string, error) {
		return c.Nginx().AddUserlist(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.Userlist, error) {
		return c.Nginx().GetUserlist(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.Userlist) error {
		return c.Nginx().UpdateUserlist(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteUserlist(ctx, id)
	},
}
