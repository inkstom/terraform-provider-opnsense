package haproxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type mailerResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	MailServers types.Set    `tfsdk:"mail_servers"`
	Sender      types.String `tfsdk:"sender"`
	Recipient   types.String `tfsdk:"recipient"`
	LogLevel    types.String `tfsdk:"log_level"`
	Timeout     types.Int64  `tfsdk:"timeout"`
	Hostname    types.String `tfsdk:"hostname"`

	Id types.String `tfsdk:"id"`
}

func mailerResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A HAProxy mailer (Services > HAProxy > Settings > Advanced > E-Mail Alerts) that sends email alerts on server state changes. HAProxy only uses it once a backend links it (`linkedMailer`, which `opnsense_haproxy_backend` does not manage yet). Requires the `os-haproxy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this mailer configuration. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Choose a name for this mailer configuration.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Choose a optional description for this mailer configuration. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"mail_servers": schema.SetAttribute{
				MarkdownDescription: "Add mailservers to this mailer configuration, i.e. 192.168.1.1:25.",
				ElementType:         types.StringType,
				Required:            true,
				Validators:          []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"sender": schema.StringAttribute{
				MarkdownDescription: "Declare the from email address to be used in both the envelope and header of email alerts.",
				Required:            true,
			},
			"recipient": schema.StringAttribute{
				MarkdownDescription: "Declare both the recipient address in the envelope and to address in the header of email alerts.",
				Required:            true,
			},
			"log_level": schema.StringAttribute{
				MarkdownDescription: "Declare the maximum log level of messages for which email alerts will be sent. This acts as a filter on the sending of email alerts. One of `emerg`, `alert`, `crit`, `err`, `warning`, `notice`, `info`, `debug`. Defaults to `\"alert\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("alert"),
				Validators:          []validator.String{stringvalidator.OneOf("emerg", "alert", "crit", "err", "warning", "notice", "info", "debug")},
			},
			"timeout": schema.Int64Attribute{
				MarkdownDescription: "Defines the time (in seconds) available for a mail/connection to be made and send to the mail server. Defaults to `30`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(30),
				Validators:          []validator.Int64{int64validator.Between(4, 10000)},
			},
			"hostname": schema.StringAttribute{
				MarkdownDescription: "Declare the to hostname address to be used when communicating with mailers. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the mailer.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertMailerSchemaToStruct(d *mailerResourceModel) (*haproxy.Mailer, error) {
	return &haproxy.Mailer{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Name:        d.Name.ValueString(),
		Description: d.Description.ValueString(),
		Mailservers: api.SelectedMapList(tools.SetToStringSlice(d.MailServers)),
		Sender:      d.Sender.ValueString(),
		Recipient:   d.Recipient.ValueString(),
		Loglevel:    api.SelectedMap(d.LogLevel.ValueString()),
		Timeout:     tools.Int64ToStringNegative(d.Timeout.ValueInt64()),
		Hostname:    d.Hostname.ValueString(),
	}, nil
}

func convertMailerStructToSchema(d *haproxy.Mailer) (*mailerResourceModel, error) {
	return &mailerResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:        types.StringValue(d.Name),
		Description: types.StringValue(d.Description),
		MailServers: tools.StringSliceToSet(d.Mailservers),
		Sender:      types.StringValue(d.Sender),
		Recipient:   types.StringValue(d.Recipient),
		LogLevel:    types.StringValue(d.Loglevel.String()),
		Timeout:     types.Int64Value(tools.StringToInt64(d.Timeout)),
		Hostname:    types.StringValue(d.Hostname),
	}, nil
}
