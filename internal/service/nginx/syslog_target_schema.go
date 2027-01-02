package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type syslogTargetResourceModel struct {
	Description types.String `tfsdk:"description"`
	Host        types.String `tfsdk:"host"`
	Port        types.Int64  `tfsdk:"port"`
	Facility    types.String `tfsdk:"facility"`
	Severity    types.String `tfsdk:"severity"`
	Tag         types.String `tfsdk:"tag"`
	Hostname    types.Bool   `tfsdk:"hostname"`

	Id types.String `tfsdk:"id"`
}

func syslogTargetResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A syslog server nginx HTTP and stream servers can log to (Services > Nginx > Configuration > Logging > SYSLOG targets). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"description": schema.StringAttribute{MarkdownDescription: "Description.", Required: true},
			"host":        schema.StringAttribute{MarkdownDescription: "Host.", Required: true},
			"port":        optInt("Port.", int64validator.Between(1, 65535)),
			"facility":    optString("Facility. One of `kern`, `user`, `mail`, `daemon`, `auth`, `intern`, `lpr`, `news`, `uucp`, `clock`, `authpriv`, `ftp`, `ntp`, `audit`, `alert`, `cron`, `local0`, `local1`, `local2`, `local3`, `local4`, `local5`, `local6`, `local7`.", "local7", stringvalidator.OneOf("kern", "user", "mail", "daemon", "auth", "intern", "lpr", "news", "uucp", "clock", "authpriv", "ftp", "ntp", "audit", "alert", "cron", "local0", "local1", "local2", "local3", "local4", "local5", "local6", "local7")),
			"severity":    optString("Severity. One of `debug`, `info`, `notice`, `warn`, `error`, `crit`, `alert`, `emerg`.", "error", stringvalidator.OneOf("debug", "info", "notice", "warn", "error", "crit", "alert", "emerg")),
			"tag":         optString("Tag.", ""),
			"hostname":    tools.OptBool("Add the hostname to syslog messages.", true),
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the syslog target.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSyslogTargetSchemaToStruct(d *syslogTargetResourceModel) (*nginx.SyslogTarget, error) {
	return &nginx.SyslogTarget{
		Description: d.Description.ValueString(),
		Host:        d.Host.ValueString(),
		Port:        tools.IntOrEmpty(d.Port),
		Facility:    api.SelectedMap(d.Facility.ValueString()),
		Severity:    api.SelectedMap(d.Severity.ValueString()),
		Tag:         d.Tag.ValueString(),
		Nohostname:  tools.BoolToString(!d.Hostname.ValueBool()),
	}, nil
}

func convertSyslogTargetStructToSchema(d *nginx.SyslogTarget) (*syslogTargetResourceModel, error) {
	return &syslogTargetResourceModel{
		Description: types.StringValue(d.Description),
		Host:        types.StringValue(d.Host),
		Port:        tools.StringToInt64Null(d.Port),
		Facility:    types.StringValue(d.Facility.String()),
		Severity:    types.StringValue(d.Severity.String()),
		Tag:         types.StringValue(d.Tag),
		Hostname:    types.BoolValue(!tools.StringToBool(d.Nohostname)),
	}, nil
}
