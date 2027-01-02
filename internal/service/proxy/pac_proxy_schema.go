package proxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/proxy"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type pacProxyResourceModel struct {
	Name        types.String `tfsdk:"name"`
	ProxyType   types.String `tfsdk:"proxy_type"`
	URL         types.String `tfsdk:"url"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func pacProxyResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A proxy that PAC rules can hand out (Services > Web Proxy > Administration > Proxy Auto Config > Proxies). Requires the `os-squid` plugin.",
		Attributes: map[string]schema.Attribute{
			"name":        schema.StringAttribute{MarkdownDescription: "Enter a name for this proxy.", Required: true},
			"proxy_type":  schema.StringAttribute{MarkdownDescription: "Choose a proxy type. Usually you should use Direct for a direct connection or Proxy for a Proxy. One of `PROXY`, `DIRECT`, `HTTP`, `HTTPS`, `SOCKS`, `SOCKS4`, `SOCKS5`.", Required: true, Validators: []validator.String{stringvalidator.OneOf("PROXY", "DIRECT", "HTTP", "HTTPS", "SOCKS", "SOCKS4", "SOCKS5")}},
			"url":         optString("Enter a proxy URL in the form proxy.example.com:3128."),
			"description": optString("Enter a description for this proxy for your reference."),
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the PAC proxy.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertPacProxySchemaToStruct(d *pacProxyResourceModel) (*proxy.PacProxy, error) {
	return &proxy.PacProxy{Proxy: proxy.PacProxyItem{
		Name:        d.Name.ValueString(),
		ProxyType:   api.SelectedMap(d.ProxyType.ValueString()),
		Url:         d.URL.ValueString(),
		Description: d.Description.ValueString(),
	}}, nil
}

func convertPacProxyStructToSchema(d *proxy.PacProxy) (*pacProxyResourceModel, error) {
	return &pacProxyResourceModel{
		Name:        types.StringValue(d.Proxy.Name),
		ProxyType:   types.StringValue(string(d.Proxy.ProxyType)),
		URL:         types.StringValue(d.Proxy.Url),
		Description: types.StringValue(d.Proxy.Description),
	}, nil
}
