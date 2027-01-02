package haproxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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

type healthCheckResourceModel struct {
	Name                  types.String `tfsdk:"name"`
	Description           types.String `tfsdk:"description"`
	Type                  types.String `tfsdk:"type"`
	Interval              types.String `tfsdk:"interval"`
	SSL                   types.String `tfsdk:"ssl"`
	SSLSNI                types.String `tfsdk:"ssl_sni"`
	CheckPort             types.Int64  `tfsdk:"check_port"`
	HttpMethod            types.String `tfsdk:"http_method"`
	HttpUri               types.String `tfsdk:"http_uri"`
	HttpVersion           types.String `tfsdk:"http_version"`
	HttpHost              types.String `tfsdk:"http_host"`
	HttpExpressionEnabled types.Bool   `tfsdk:"http_expression_enabled"`
	HttpExpression        types.String `tfsdk:"http_expression"`
	HttpNegate            types.Bool   `tfsdk:"http_negate"`
	HttpValue             types.String `tfsdk:"http_value"`
	TcpEnabled            types.Bool   `tfsdk:"tcp_enabled"`
	TcpSendValue          types.String `tfsdk:"tcp_send_value"`
	TcpMatchType          types.String `tfsdk:"tcp_match_type"`
	TcpNegate             types.Bool   `tfsdk:"tcp_negate"`
	TcpMatchValue         types.String `tfsdk:"tcp_match_value"`
	AgentPort             types.Int64  `tfsdk:"agent_port"`
	MysqlUser             types.String `tfsdk:"mysql_user"`
	MysqlPost41           types.Bool   `tfsdk:"mysql_post41"`
	PgsqlUser             types.String `tfsdk:"pgsql_user"`
	SmtpDomain            types.String `tfsdk:"smtp_domain"`
	EsmtpDomain           types.String `tfsdk:"esmtp_domain"`

	Id types.String `tfsdk:"id"`
}

func healthCheckResourceSchema() schema.Schema {
	str := func(desc, def string, v ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: desc,
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(def),
			Validators:          v,
		}
	}
	boolean := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{
			MarkdownDescription: desc + " Defaults to `false`.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		}
	}
	port := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{
			MarkdownDescription: desc + " `-1` leaves it empty. Defaults to `-1`.",
			Optional:            true,
			Computed:            true,
			Default:             int64default.StaticInt64(-1),
			Validators:          []validator.Int64{int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 65535))},
		}
	}

	return schema.Schema{
		MarkdownDescription: "A HAProxy health monitor. It takes effect once a backend pool uses it. Requires the `os-haproxy` plugin.",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Name to identify this Health Monitor.",
				Required:            true,
			},
			"description": str("Description for this Health Monitor. Defaults to `\"\"`.", ""),
			"type": str("Select type of health check: `tcp`, `http`, `agent`, `ldap`, `mysql`, `pgsql`, `redis`, `smtp`, `esmtp` or `ssl`. Defaults to `\"http\"`.", "http",
				stringvalidator.OneOf("tcp", "http", "agent", "ldap", "mysql", "pgsql", "redis", "smtp", "esmtp", "ssl")),
			"interval": str("Select interval (in milliseconds) between two consecutive health checks. This value can be overriden in backend pool and real server configuration. A number, optionally followed by `d`, `h`, `m`, `s`, `ms` or `us`. Defaults to `\"2s\"`.", "2s"),
			"ssl": str("This option forces encryption of all health checks over SSL, regardless of whether the server uses SSL or not for the normal traffic: `nopref` (use server settings), `ssl` (force SSL), `sslsni` (force SSL and SNI) or `nossl` (force no SSL). Defaults to `\"nopref\"`.", "nopref",
				stringvalidator.OneOf("nopref", "ssl", "sslsni", "nossl")),
			"ssl_sni":    str("The host name sent in the SNI TLS extension to the server. Overrides the server's SNI setting for health checks. Defaults to `\"\"`.", ""),
			"check_port": port("Provide an optional TCP communication port to use during health checks, i.e. 80 or 443. The server port will used for health checks when no port is specified."),
			"http_method": str("Select HTTP method for health check: `options`, `head`, `get`, `put`, `post`, `delete` or `trace`. Defaults to `\"options\"`.", "options",
				stringvalidator.OneOf("options", "head", "get", "put", "post", "delete", "trace")),
			"http_uri": str("Specify HTTP request URI for health check. Defaults to `\"/\"`.", "/"),
			"http_version": str("Select HTTP version for a HTTP health check: `http10`, `http11` or `http2`. Defaults to `\"http10\"`.", "http10",
				stringvalidator.OneOf("http10", "http11", "http2")),
			"http_host":               str("Specify HTTP host to use for health check. Requires HTTP/1.1. Defaults to `\"localhost\"`.", "localhost"),
			"http_expression_enabled": boolean("Enable the custom HTTP check."),
			"http_expression": str("Select health check expression: `status` (exact HTTP status code), `rstatus` (regular expression on the HTTP status code), `string` (exact string in the HTTP response body) or `rstring` (regular expression on the HTTP response body). Defaults to `\"\"`.", "",
				stringvalidator.OneOf("", "status", "rstatus", "string", "rstring")),
			"http_negate":    boolean("Use this to invert the meaning of the expression. os-haproxy 5.1 renders the negation after the expression keyword, which HAProxy rejects, so the configuration fails its syntax check."),
			"http_value":     str("Specify a value to match with the expression. Defaults to `\"\"`.", ""),
			"tcp_enabled":    boolean("Enable the custom TCP check."),
			"tcp_send_value": str("Data to send to the server before matching the response. Defaults to `\"\"`.", ""),
			"tcp_match_type": str("Select how to look for a specific pattern in the response: `string` (exact string), `rstring` (regular expression) or `binary` (hexadecimal string). Defaults to `\"string\"`.", "string",
				stringvalidator.OneOf("string", "rstring", "binary")),
			"tcp_negate":      boolean("Use this to invert the meaning of the expression."),
			"tcp_match_value": str("Specify the pattern to look for in the response buffer. If the match is set to binary, then the pattern must be passed as a serie of hexadecimal digits in an even number. Defaults to `\"\"`.", ""),
			"agent_port":      port("Specify the TCP port used for agent checks."),
			"mysql_user":      str("Specify the username to be used for database health checks. Defaults to `\"\"`.", ""),
			"mysql_post41":    boolean("Send checks compatible with MySQL server 4.1 and later."),
			"pgsql_user":      str("Specify the username to be used for database health checks. Defaults to `\"\"`.", ""),
			"smtp_domain":     str("Specify the domain name to present to the server for SMTP health checks. Defaults to `\"\"`.", ""),
			"esmtp_domain":    str("Specify the domain name to present to the server for ESMTP health checks. Defaults to `\"\"`.", ""),
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the health monitor.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func convertHealthCheckSchemaToStruct(d *healthCheckResourceModel) (*haproxy.Healthcheck, error) {
	return &haproxy.Healthcheck{
		Name:                  d.Name.ValueString(),
		Description:           d.Description.ValueString(),
		Type:                  api.SelectedMap(d.Type.ValueString()),
		Interval:              d.Interval.ValueString(),
		SSL:                   api.SelectedMap(d.SSL.ValueString()),
		SSLSNI:                d.SSLSNI.ValueString(),
		CheckPort:             tools.Int64ToStringNegative(d.CheckPort.ValueInt64()),
		HttpMethod:            api.SelectedMap(d.HttpMethod.ValueString()),
		HttpUri:               d.HttpUri.ValueString(),
		HttpVersion:           api.SelectedMap(d.HttpVersion.ValueString()),
		HttpHost:              d.HttpHost.ValueString(),
		HttpExpressionEnabled: tools.BoolToString(d.HttpExpressionEnabled.ValueBool()),
		HttpExpression:        api.SelectedMap(d.HttpExpression.ValueString()),
		HttpNegate:            tools.BoolToString(d.HttpNegate.ValueBool()),
		HttpValue:             d.HttpValue.ValueString(),
		TcpEnabled:            tools.BoolToString(d.TcpEnabled.ValueBool()),
		TcpSendValue:          d.TcpSendValue.ValueString(),
		TcpMatchType:          api.SelectedMap(d.TcpMatchType.ValueString()),
		TcpNegate:             tools.BoolToString(d.TcpNegate.ValueBool()),
		TcpMatchValue:         d.TcpMatchValue.ValueString(),
		AgentPort:             tools.Int64ToStringNegative(d.AgentPort.ValueInt64()),
		MysqlUser:             d.MysqlUser.ValueString(),
		MysqlPost41:           tools.BoolToString(d.MysqlPost41.ValueBool()),
		PgsqlUser:             d.PgsqlUser.ValueString(),
		SmtpDomain:            d.SmtpDomain.ValueString(),
		EsmtpDomain:           d.EsmtpDomain.ValueString(),
	}, nil
}

func convertHealthCheckStructToSchema(d *haproxy.Healthcheck) (*healthCheckResourceModel, error) {
	return &healthCheckResourceModel{
		Name:                  types.StringValue(d.Name),
		Description:           types.StringValue(d.Description),
		Type:                  types.StringValue(d.Type.String()),
		Interval:              types.StringValue(d.Interval),
		SSL:                   types.StringValue(d.SSL.String()),
		SSLSNI:                types.StringValue(d.SSLSNI),
		CheckPort:             types.Int64Value(tools.StringToInt64(d.CheckPort)),
		HttpMethod:            types.StringValue(d.HttpMethod.String()),
		HttpUri:               types.StringValue(d.HttpUri),
		HttpVersion:           types.StringValue(d.HttpVersion.String()),
		HttpHost:              types.StringValue(d.HttpHost),
		HttpExpressionEnabled: types.BoolValue(tools.StringToBool(d.HttpExpressionEnabled)),
		HttpExpression:        types.StringValue(d.HttpExpression.String()),
		HttpNegate:            types.BoolValue(tools.StringToBool(d.HttpNegate)),
		HttpValue:             types.StringValue(d.HttpValue),
		TcpEnabled:            types.BoolValue(tools.StringToBool(d.TcpEnabled)),
		TcpSendValue:          types.StringValue(d.TcpSendValue),
		TcpMatchType:          types.StringValue(d.TcpMatchType.String()),
		TcpNegate:             types.BoolValue(tools.StringToBool(d.TcpNegate)),
		TcpMatchValue:         types.StringValue(d.TcpMatchValue),
		AgentPort:             types.Int64Value(tools.StringToInt64(d.AgentPort)),
		MysqlUser:             types.StringValue(d.MysqlUser),
		MysqlPost41:           types.BoolValue(tools.StringToBool(d.MysqlPost41)),
		PgsqlUser:             types.StringValue(d.PgsqlUser),
		SmtpDomain:            types.StringValue(d.SmtpDomain),
		EsmtpDomain:           types.StringValue(d.EsmtpDomain),
	}, nil
}
