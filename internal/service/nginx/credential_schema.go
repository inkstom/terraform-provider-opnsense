package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type credentialResourceModel struct {
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`

	Id types.String `tfsdk:"id"`
}

func credentialResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A user name and password for nginx basic authentication (Services > Nginx > Configuration > Access > Credentials). OPNsense stores the password in plain text and returns it from the API. Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{MarkdownDescription: "Username.", Required: true},
			"password": schema.StringAttribute{MarkdownDescription: "Password.", Required: true, Sensitive: true},
			"id":       schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the credential.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertCredentialSchemaToStruct(d *credentialResourceModel) (*nginx.Credential, error) {
	return &nginx.Credential{
		Username: d.Username.ValueString(),
		Password: d.Password.ValueString(),
	}, nil
}

func convertCredentialStructToSchema(d *nginx.Credential) (*credentialResourceModel, error) {
	return &credentialResourceModel{
		Username: types.StringValue(d.Username),
		Password: types.StringValue(d.Password),
	}, nil
}
