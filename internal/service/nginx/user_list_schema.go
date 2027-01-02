package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type userListResourceModel struct {
	Name  types.String `tfsdk:"name"`
	Users types.Set    `tfsdk:"users"`

	Id types.String `tfsdk:"id"`
}

func userListResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A list of credentials for nginx basic authentication (Services > Nginx > Configuration > Access > User List). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"name":  schema.StringAttribute{MarkdownDescription: "Name.", Required: true},
			"users": schema.SetAttribute{MarkdownDescription: "The credentials in this list. IDs of `opnsense_nginx_credential` resources.", ElementType: types.StringType, Required: true},
			"id":    schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the user list.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertUserListSchemaToStruct(d *userListResourceModel) (*nginx.Userlist, error) {
	return &nginx.Userlist{
		Name:  d.Name.ValueString(),
		Users: api.SelectedMapList(tools.SetToStringSlice(d.Users)),
	}, nil
}

func convertUserListStructToSchema(d *nginx.Userlist) (*userListResourceModel, error) {
	return &userListResourceModel{
		Name:  types.StringValue(d.Name),
		Users: tools.StringSliceToSet(d.Users),
	}, nil
}
