package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type cachePathResourceModel struct {
	Path        types.String `tfsdk:"path"`
	Size        types.Int64  `tfsdk:"size"`
	Inactive    types.Int64  `tfsdk:"inactive"`
	UseTempPath types.Bool   `tfsdk:"use_temp_path"`
	MaxSize     types.Int64  `tfsdk:"max_size"`

	Id types.String `tfsdk:"id"`
}

func cachePathResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An nginx proxy cache directory (Services > Nginx > Configuration > HTTP(S) > Cache Path). nginx creates the directory when it starts; destroying the resource leaves the directory and its cached files on disk. Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"path":          schema.StringAttribute{MarkdownDescription: "Path.", Required: true},
			"size":          schema.Int64Attribute{MarkdownDescription: "Size of the cache keys zone in megabytes. nginx rejects the rendered configuration without it.", Required: true, Validators: []validator.Int64{int64validator.AtLeast(10)}},
			"inactive":      optInt("Inactive Time (Minutes).", int64validator.AtLeast(1)),
			"use_temp_path": tools.OptBool("Use Temp Path.", false),
			"max_size":      optInt("Maximum Size (GB).", int64validator.AtLeast(1)),
			"id":            schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the cache path.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertCachePathSchemaToStruct(d *cachePathResourceModel) (*nginx.CachePath, error) {
	return &nginx.CachePath{
		Path:        d.Path.ValueString(),
		Size:        tools.Int64ToString(d.Size.ValueInt64()),
		Inactive:    tools.IntOrEmpty(d.Inactive),
		UseTempPath: tools.BoolToString(d.UseTempPath.ValueBool()),
		MaxSize:     tools.IntOrEmpty(d.MaxSize),
	}, nil
}

func convertCachePathStructToSchema(d *nginx.CachePath) (*cachePathResourceModel, error) {
	return &cachePathResourceModel{
		Path:        types.StringValue(d.Path),
		Size:        types.Int64Value(tools.StringToInt64(d.Size)),
		Inactive:    tools.StringToInt64Null(d.Inactive),
		UseTempPath: types.BoolValue(tools.StringToBool(d.UseTempPath)),
		MaxSize:     tools.StringToInt64Null(d.MaxSize),
	}, nil
}
