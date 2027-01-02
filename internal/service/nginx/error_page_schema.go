package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type errorPageResourceModel struct {
	Name        types.String `tfsdk:"name"`
	StatusCodes types.Set    `tfsdk:"status_codes"`
	PageContent types.String `tfsdk:"page_content"`
	Redirect    types.String `tfsdk:"redirect"`
	Response    types.String `tfsdk:"response"`

	Id types.String `tfsdk:"id"`
}

func errorPageResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A custom nginx error page (Services > Nginx > Configuration > HTTP(S) > Error Pages). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"name":         schema.StringAttribute{MarkdownDescription: "Enter a name for your error page.", Required: true},
			"status_codes": schema.SetAttribute{MarkdownDescription: "Status codes this page replaces. One of `400`, `401`, `403`, `404`, `405`, `407`, `408`, `410`, `415`, `429`, `431`, `500`, `501`, `502`, `503`, `504`.", ElementType: types.StringType, Required: true, Validators: []validator.Set{setvalidator.ValueStringsAre(stringvalidator.OneOf("400", "401", "403", "404", "405", "407", "408", "410", "415", "429", "431", "500", "501", "502", "503", "504"))}},
			"page_content": optString("HTML content of the error page. Required unless `redirect` is set, and must be empty when it is.", ""),
			"redirect":     optString("Instead of displaying a static error page redirect to a URL.", ""),
			"response":     optString("Optionally enter a HTTP status code to change the response to. This does not work in combination with a redirection target. One of `\"\"`, `200`, `300`, `301`, `302`, `401`, `403`, `404`, `451`, `500`, `503`.", "", stringvalidator.OneOf("", "200", "300", "301", "302", "401", "403", "404", "451", "500", "503")),
			"id":           schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the error page.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertErrorPageSchemaToStruct(d *errorPageResourceModel) (*nginx.Errorpage, error) {
	return &nginx.Errorpage{
		Name:        d.Name.ValueString(),
		Statuscodes: api.SelectedMapList(tools.SetToStringSlice(d.StatusCodes)),
		Pagecontent: d.PageContent.ValueString(),
		Redirect:    d.Redirect.ValueString(),
		Response:    api.SelectedMap(d.Response.ValueString()),
	}, nil
}

func convertErrorPageStructToSchema(d *nginx.Errorpage) (*errorPageResourceModel, error) {
	return &errorPageResourceModel{
		Name:        types.StringValue(d.Name),
		StatusCodes: tools.StringSliceToSet(d.Statuscodes),
		PageContent: types.StringValue(d.Pagecontent),
		Redirect:    types.StringValue(d.Redirect),
		Response:    types.StringValue(d.Response.String()),
	}, nil
}
