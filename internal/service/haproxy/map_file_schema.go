package haproxy

import (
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

type mapFileResourceModel struct {
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Type        types.String `tfsdk:"type"`
	Content     types.String `tfsdk:"content"`
	Url         types.String `tfsdk:"url"`

	Id types.String `tfsdk:"id"`
}

func mapFileResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A HAProxy map file that conditions and rules can look values up in. OPNsense exports it to `/tmp/haproxy/mapfiles` and leaves that file behind on destroy. Requires the `os-haproxy` plugin.",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Name to identify this map file.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description for this map file. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The type of the map data: `beg` (key begins with requested value), `dom` (domains), `end` (key ends with requested value), `int` (integers), `ip` (IPs), `reg` (regular expressions), `str` (strings) or `sub` (substring matches requested value). Defaults to `\"dom\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("dom"),
				Validators:          []validator.String{stringvalidator.OneOf("beg", "dom", "end", "int", "ip", "reg", "str", "sub")},
			},
			"content": schema.StringAttribute{
				MarkdownDescription: "The content of the map file. See the [HAProxy documentation](http://docs.haproxy.org/3.2/configuration.html#map) for a full description. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "A URL from which the map file will be downloaded. The contents will be cached until next reload/restart of HAProxy. If the download fails, then the specified content will be used instead. In order to enable automatic updates of map files, setup a cron job that periodically reloads HAProxy. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the map file.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func convertMapFileSchemaToStruct(d *mapFileResourceModel) (*haproxy.Mapfile, error) {
	return &haproxy.Mapfile{
		Name:        d.Name.ValueString(),
		Description: d.Description.ValueString(),
		Type:        api.SelectedMap(d.Type.ValueString()),
		Content:     d.Content.ValueString(),
		Url:         d.Url.ValueString(),
	}, nil
}

func convertMapFileStructToSchema(d *haproxy.Mapfile) (*mapFileResourceModel, error) {
	return &mapFileResourceModel{
		Name:        types.StringValue(d.Name),
		Description: types.StringValue(d.Description),
		Type:        types.StringValue(d.Type.String()),
		Content:     types.StringValue(d.Content),
		Url:         types.StringValue(d.Url),
	}, nil
}
