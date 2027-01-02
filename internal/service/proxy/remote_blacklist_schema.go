package proxy

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/proxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type remoteBlacklistResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Filename    types.String `tfsdk:"filename"`
	URL         types.String `tfsdk:"url"`
	Username    types.String `tfsdk:"username"`
	Password    types.String `tfsdk:"password"`
	VerifySSL   types.Bool   `tfsdk:"verify_ssl"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func remoteBlacklistResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A remote access control list (Services > Web Proxy > Administration > Forward Proxy > Remote Access Control Lists). Creating it only stores the list; OPNsense downloads it when the lists are fetched (GUI **Download ACLs**, or the update cron job). Requires the `os-squid` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     tools.OptBool("Enable this blacklist.", true),
			"filename":    schema.StringAttribute{MarkdownDescription: "Enter a filename for storing the blacklist.", Required: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9]{1,245}\.?[a-zA-z0-9]{1,10}$`), "may only contain letters, digits and one dot")}},
			"url":         schema.StringAttribute{MarkdownDescription: "Enter an url to fetch the blacklist from.", Required: true},
			"username":    optString("User name for the download, if the server needs one."),
			"password":    tools.Sensitive(optString("Password for the download, if the server needs one. OPNsense stores it in plain text and returns it from the API.")),
			"verify_ssl":  tools.OptBool("Validate the SSL certificate of the download server. Disable it for self-signed certificates.", true),
			"description": schema.StringAttribute{MarkdownDescription: "Enter a description to explain what this blacklist is intended for.", Required: true},
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the remote blacklist.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertRemoteBlacklistSchemaToStruct(d *remoteBlacklistResourceModel) (*proxy.RemoteBlacklist, error) {
	return &proxy.RemoteBlacklist{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Filename:    d.Filename.ValueString(),
		Url:         d.URL.ValueString(),
		Username:    d.Username.ValueString(),
		Password:    d.Password.ValueString(),
		SslNoVerify: tools.BoolToString(!d.VerifySSL.ValueBool()),
		Description: d.Description.ValueString(),
	}, nil
}

func convertRemoteBlacklistStructToSchema(d *proxy.RemoteBlacklist) (*remoteBlacklistResourceModel, error) {
	return &remoteBlacklistResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Filename:    types.StringValue(d.Filename),
		URL:         types.StringValue(d.Url),
		Username:    types.StringValue(d.Username),
		Password:    types.StringValue(d.Password),
		VerifySSL:   types.BoolValue(!tools.StringToBool(d.SslNoVerify)),
		Description: types.StringValue(d.Description),
	}, nil
}
