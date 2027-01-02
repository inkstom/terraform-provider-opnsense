package haproxy

import (
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type errorFileResourceModel struct {
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Code        types.String `tfsdk:"code"`
	Content     types.String `tfsdk:"content"`

	Id types.String `tfsdk:"id"`
}

func errorFileResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A HAProxy error message (`errorfile`): the response HAProxy sends for one HTTP status code it detects itself. It takes effect once a public service or backend pool uses it. OPNsense exports it to `/tmp/haproxy/errorfiles` and leaves that file behind on destroy. Requires the `os-haproxy` plugin.",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Name to identify this error message.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description for this error message. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"code": schema.StringAttribute{
				MarkdownDescription: "The HTTP status code: `200`, `400`, `403`, `405`, `408`, `429`, `500`, `502`, `503` or `504`. Error messages are not meant to rewrite errors returned by the server, but errors detected and returned by HAProxy.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf("200", "400", "403", "405", "408", "429", "500", "502", "503", "504")},
			},
			"content": schema.StringAttribute{
				MarkdownDescription: "The content of the error message. The message must represent the full HTTP response and include required HTTP headers. It should not exceed the configured buffer size, which generally is 8 or 16 kB.",
				Required:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the error message.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// OPNsense keys the status codes as x200, x400, ...
func convertErrorFileSchemaToStruct(d *errorFileResourceModel) (*haproxy.Errorfile, error) {
	return &haproxy.Errorfile{
		Name:        d.Name.ValueString(),
		Description: d.Description.ValueString(),
		Code:        api.SelectedMap("x" + d.Code.ValueString()),
		Content:     d.Content.ValueString(),
	}, nil
}

func convertErrorFileStructToSchema(d *haproxy.Errorfile) (*errorFileResourceModel, error) {
	return &errorFileResourceModel{
		Name:        types.StringValue(d.Name),
		Description: types.StringValue(d.Description),
		Code:        types.StringValue(strings.TrimPrefix(d.Code.String(), "x")),
		Content:     types.StringValue(d.Content),
	}, nil
}
