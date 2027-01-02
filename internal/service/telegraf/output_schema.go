package telegraf

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/telegraf"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const outputID = "telegraf_output"

type outputResourceModel struct {
	InfluxEnabled                   types.Bool   `tfsdk:"influx_enabled"`
	InfluxURL                       types.String `tfsdk:"influx_url"`
	InfluxDatabase                  types.String `tfsdk:"influx_database"`
	InfluxTimeout                   types.Int64  `tfsdk:"influx_timeout"`
	InfluxNamePrefix                types.String `tfsdk:"influx_name_prefix"`
	InfluxUsername                  types.String `tfsdk:"influx_username"`
	InfluxPassword                  types.String `tfsdk:"influx_password"`
	InfluxInsecureSkipVerify        types.Bool   `tfsdk:"influx_insecure_skip_verify"`
	GraphiteEnabled                 types.Bool   `tfsdk:"graphite_enabled"`
	GraphiteServer                  types.String `tfsdk:"graphite_server"`
	GraphitePrefix                  types.String `tfsdk:"graphite_prefix"`
	GraphiteTemplate                types.String `tfsdk:"graphite_template"`
	GraphiteTLS                     types.Bool   `tfsdk:"graphite_tls"`
	GraphiteTLSVerify               types.Bool   `tfsdk:"graphite_tls_verify"`
	GraphiteTagSupport              types.Bool   `tfsdk:"graphite_tag_support"`
	GraylogEnabled                  types.Bool   `tfsdk:"graylog_enabled"`
	GraylogServer                   types.String `tfsdk:"graylog_server"`
	ElasticEnabled                  types.Bool   `tfsdk:"elastic_enabled"`
	ElasticURL                      types.String `tfsdk:"elastic_url"`
	ElasticUsername                 types.String `tfsdk:"elastic_username"`
	ElasticPassword                 types.String `tfsdk:"elastic_password"`
	ElasticTimeout                  types.Int64  `tfsdk:"elastic_timeout"`
	ElasticIndexName                types.String `tfsdk:"elastic_index_name"`
	PrometheusEnabled               types.Bool   `tfsdk:"prometheus_enabled"`
	PrometheusPort                  types.Int64  `tfsdk:"prometheus_port"`
	PrometheusExclude               types.Set    `tfsdk:"prometheus_exclude"`
	PrometheusStringAsLabel         types.Bool   `tfsdk:"prometheus_string_as_label"`
	InfluxV2Enabled                 types.Bool   `tfsdk:"influx_v2_enabled"`
	InfluxV2URL                     types.String `tfsdk:"influx_v2_url"`
	InfluxV2Token                   types.String `tfsdk:"influx_v2_token"`
	InfluxV2Organization            types.String `tfsdk:"influx_v2_organization"`
	InfluxV2Bucket                  types.String `tfsdk:"influx_v2_bucket"`
	InfluxV2InsecureSkipVerify      types.Bool   `tfsdk:"influx_v2_insecure_skip_verify"`
	InfluxV2Timeout                 types.Int64  `tfsdk:"influx_v2_timeout"`
	DatadogEnabled                  types.Bool   `tfsdk:"datadog_enabled"`
	DatadogURL                      types.String `tfsdk:"datadog_url"`
	DatadogAPIKey                   types.String `tfsdk:"datadog_api_key"`
	MQTTEnabled                     types.Bool   `tfsdk:"mqtt_enabled"`
	MQTTTopicPrefix                 types.String `tfsdk:"mqtt_topic_prefix"`
	MQTTTopic                       types.String `tfsdk:"mqtt_topic"`
	MQTTServers                     types.Set    `tfsdk:"mqtt_servers"`
	MQTTInsecureSkipVerify          types.Bool   `tfsdk:"mqtt_insecure_skip_verify"`
	MQTTClientID                    types.String `tfsdk:"mqtt_client_id"`
	MQTTQoS                         types.Int64  `tfsdk:"mqtt_qos"`
	MQTTRetain                      types.Bool   `tfsdk:"mqtt_retain"`
	MQTTTimeout                     types.Int64  `tfsdk:"mqtt_timeout"`
	MQTTUsername                    types.String `tfsdk:"mqtt_username"`
	MQTTPassword                    types.String `tfsdk:"mqtt_password"`
	MQTTLayout                      types.String `tfsdk:"mqtt_layout"`
	MQTTDataFormat                  types.String `tfsdk:"mqtt_data_format"`
	OpentelemetryEnabled            types.Bool   `tfsdk:"opentelemetry_enabled"`
	OpentelemetryServer             types.String `tfsdk:"opentelemetry_server"`
	OpentelemetryInsecureSkipVerify types.Bool   `tfsdk:"opentelemetry_insecure_skip_verify"`
	OpentelemetryTimeout            types.Int64  `tfsdk:"opentelemetry_timeout"`
	OpentelemetryCompression        types.String `tfsdk:"opentelemetry_compression"`
	OpentelemetryHeaderName         types.String `tfsdk:"opentelemetry_header_name"`
	OpentelemetryHeaderValue        types.String `tfsdk:"opentelemetry_header_value"`

	Id types.String `tfsdk:"id"`
}

func outputResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Telegraf output plugins (Services > Telegraf > Output). OPNsense stores the passwords, tokens and API keys in plain text and returns them from the API. Requires the `os-telegraf` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"telegraf_output\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"influx_enabled":                     tools.KeepBool("This will enable InfluxDB as output."),
			"influx_url":                         tools.KeepString("Set the URL where metrics should be sent to. Format is without square brackets, just like http://192.168.0.1:8086."),
			"influx_database":                    tools.KeepString("Set the name of the database on InfluxDB."),
			"influx_timeout":                     tools.KeepInt("Write timeout for the InfluxDB client, in seconds. `0` means no timeout (not recommended). `-1` leaves it empty."),
			"influx_name_prefix":                 tools.KeepString("Specifies a prefix to attach to the measurement name, formatted as a string."),
			"influx_username":                    tools.KeepString("Set the username for authentication."),
			"influx_password":                    tools.Sensitive(tools.KeepString("Set the password for authentication.")),
			"influx_insecure_skip_verify":        tools.KeepBool("This will skip chain and host verification."),
			"graphite_enabled":                   tools.KeepBool("This will enable Graphite as output."),
			"graphite_server":                    tools.KeepString("Set the IP and port where metrics should be sent to. Format is without square brackets, just like localhost:2003."),
			"graphite_prefix":                    tools.KeepString("Set an optional prefix to the metrics."),
			"graphite_template":                  tools.KeepString("Use a specific output template. For usage see https://github.com/influxdata/telegraf/blob/master/docs/DATA_FORMATS_OUTPUT.md."),
			"graphite_tls":                       tools.KeepBool("Use an SSL/TLS connection to Graphite."),
			"graphite_tls_verify":                tools.KeepBool("This will enable verification of a secure connection to Graphite. Default is disabled for compatibility reasons."),
			"graphite_tag_support":               tools.KeepBool("This will enable support for tags."),
			"graylog_enabled":                    tools.KeepBool("This will enable Graylog as output."),
			"graylog_server":                     tools.KeepString("Set the IP and port where metrics should be sent to. Format is without square brackets, just like localhost:12201."),
			"elastic_enabled":                    tools.KeepBool("This will enable Elasticsearch as output."),
			"elastic_url":                        tools.KeepString("Set the URL where metrics should be sent to. Format is without square brackets, just like http://192.168.0.1:9200."),
			"elastic_username":                   tools.KeepString("Optional HTTP basic authentication details for Elasticsearch."),
			"elastic_password":                   tools.Sensitive(tools.KeepString("Optional HTTP basic authentication details for Elasticsearch.")),
			"elastic_timeout":                    tools.KeepInt("Write timeout for the Elasticsearch client, in seconds. `0` means no timeout (not recommended). `-1` leaves it empty."),
			"elastic_index_name":                 tools.KeepString("Set the index name."),
			"prometheus_enabled":                 tools.KeepBool("This will enable Prometheus as output."),
			"prometheus_port":                    tools.KeepInt("Port to listen on. `-1` leaves it empty.", int64validator.Between(1, 65535)),
			"prometheus_exclude":                 tools.KeepSet("Collectors to exclude: `gocollector`, `process`. Empty enables both.", setvalidator.ValueStringsAre(stringvalidator.OneOf("gocollector", "process"))),
			"prometheus_string_as_label":         tools.KeepBool("Send string metrics as Prometheus labels."),
			"influx_v2_enabled":                  tools.KeepBool("This will enable InfluxDB v2 as output."),
			"influx_v2_url":                      tools.KeepString("Set the URL where metrics should be sent to. Format is without square brackets, just like http://192.168.0.1:9999."),
			"influx_v2_token":                    tools.Sensitive(tools.KeepString("Influx v2 authentication token.")),
			"influx_v2_organization":             tools.KeepString("Set the name of the organization in Influx v2."),
			"influx_v2_bucket":                   tools.KeepString("Set the name of the bucket in Influx v2."),
			"influx_v2_insecure_skip_verify":     tools.KeepBool("This will skip chain and host verification."),
			"influx_v2_timeout":                  tools.KeepInt("Flush timeout for the v2 Telegraf output, in seconds. `0` means no timeout, but is not recommended. Increase if you get timeout errors. `-1` leaves it empty."),
			"datadog_enabled":                    tools.KeepBool("This will enable Datadog output."),
			"datadog_url":                        tools.KeepString("Set the URL where metrics should be sent to. Format is without square brackets, just like https://app.datadoghq.com/api/v1/series."),
			"datadog_api_key":                    tools.Sensitive(tools.KeepString("Set the API Key for accessing Datadog.")),
			"mqtt_enabled":                       tools.KeepBool("This will enable writes to a MQTT Broker acting as a mqtt Producer."),
			"mqtt_topic_prefix":                  tools.KeepString("MQTT Topic Prefix - Will be overidden by the Topic if defined below."),
			"mqtt_topic":                         tools.KeepString("MQTT Topic for produced messages. if left blank, will default to [ mqtt_topic_prefix/{{ .Hostname }}/{{ .PluginName }} ]."),
			"mqtt_servers":                       tools.KeepSet("URL of MQTT brokers. Format is without square brackets, just like localhost:8083 or mqtts://server.net:8883. The same credentials will be used when defining multiple brokers."),
			"mqtt_insecure_skip_verify":          tools.KeepBool("Use TLS, but skip chain and host verification."),
			"mqtt_client_id":                     tools.KeepString("Client ID, if not set a random ID is generated."),
			"mqtt_qos":                           tools.KeepInt("QoS policy for messages. 0 = at most once, 1 = at least once, 2 = exactly once. Defaults to 2.", int64validator.Between(0, 2)),
			"mqtt_retain":                        tools.KeepBool("When selected, metrics will have the RETAIN flag set."),
			"mqtt_timeout":                       tools.KeepInt("Timeout for write operations, in seconds. `-1` leaves it empty."),
			"mqtt_username":                      tools.KeepString("Set the username for authentication."),
			"mqtt_password":                      tools.Sensitive(tools.KeepString("Set the password for authentication.")),
			"mqtt_layout":                        tools.KeepString("Data layout to output. Defaults to \"non-batch\". One of `non-batch`, `batch`, `field`.", stringvalidator.OneOf("non-batch", "batch", "field")),
			"mqtt_data_format":                   tools.KeepString("Data format to output. Defaults to \"influx\". One of `carbon2`, `cloudevents`, `csv`, `graphite`, `influx`, `json`, `msgpack`, `nowmetric`, `prometheus`, `prometheusremotewrite`, `splunkmetric`, `wavefront`.", stringvalidator.OneOf("carbon2", "cloudevents", "csv", "graphite", "influx", "json", "msgpack", "nowmetric", "prometheus", "prometheusremotewrite", "splunkmetric", "wavefront")),
			"opentelemetry_enabled":              tools.KeepBool("This will enable OpenTelemetry as output."),
			"opentelemetry_server":               tools.KeepString("For gRPC, set the address and port, e.g. 192.168.0.1:4317. For HTTP, use a full URL, e.g. https://collector.example.com/v1/metrics."),
			"opentelemetry_insecure_skip_verify": tools.KeepBool("This will skip chain and host verification."),
			"opentelemetry_timeout":              tools.KeepInt("Write timeout, in seconds. `0` means no timeout (not recommended). `-1` leaves it empty."),
			"opentelemetry_compression":          tools.KeepString("Set the compression mode. One of `gzip`, `none`.", stringvalidator.OneOf("gzip", "none")),
			"opentelemetry_header_name":          tools.KeepString("Name of an additional HTTP header to send with requests, e.g. Authorization."),
			"opentelemetry_header_value":         tools.Sensitive(tools.KeepString("Value for the custom header, e.g. Bearer your-token-here.")),
			"id":                                 schema.StringAttribute{Computed: true, MarkdownDescription: "Always `telegraf_output`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertOutputSchemaToStruct(d *outputResourceModel) (*telegraf.Output, error) {
	return &telegraf.Output{
		InfluxEnable:                    tools.BoolToString(d.InfluxEnabled.ValueBool()),
		InfluxUrl:                       d.InfluxURL.ValueString(),
		InfluxDatabase:                  d.InfluxDatabase.ValueString(),
		InfluxTimeout:                   tools.Int64ToStringNegative(d.InfluxTimeout.ValueInt64()),
		InfluxNamePrefix:                d.InfluxNamePrefix.ValueString(),
		InfluxUsername:                  d.InfluxUsername.ValueString(),
		InfluxPassword:                  d.InfluxPassword.ValueString(),
		InfluxInsecureSkipVerify:        tools.BoolToString(d.InfluxInsecureSkipVerify.ValueBool()),
		GraphiteEnable:                  tools.BoolToString(d.GraphiteEnabled.ValueBool()),
		GraphiteServer:                  d.GraphiteServer.ValueString(),
		GraphitePrefix:                  d.GraphitePrefix.ValueString(),
		GraphiteTemplate:                d.GraphiteTemplate.ValueString(),
		GraphiteSslDisable:              tools.BoolToString(!d.GraphiteTLS.ValueBool()),
		GraphiteVerify:                  tools.BoolToString(d.GraphiteTLSVerify.ValueBool()),
		GraphiteTagSupport:              tools.BoolToString(d.GraphiteTagSupport.ValueBool()),
		GraylogEnable:                   tools.BoolToString(d.GraylogEnabled.ValueBool()),
		GraylogServer:                   d.GraylogServer.ValueString(),
		ElasticEnable:                   tools.BoolToString(d.ElasticEnabled.ValueBool()),
		ElasticUrl:                      d.ElasticURL.ValueString(),
		ElasticUsername:                 d.ElasticUsername.ValueString(),
		ElasticPassword:                 d.ElasticPassword.ValueString(),
		ElasticTimeout:                  tools.Int64ToStringNegative(d.ElasticTimeout.ValueInt64()),
		ElasticIndexName:                d.ElasticIndexName.ValueString(),
		PrometheusEnable:                tools.BoolToString(d.PrometheusEnabled.ValueBool()),
		PrometheusListen:                tools.Int64ToStringNegative(d.PrometheusPort.ValueInt64()),
		PrometheusExclude:               api.SelectedMapList(tools.SetToStringSlice(d.PrometheusExclude)),
		PrometheusStringAsLabel:         tools.BoolToString(d.PrometheusStringAsLabel.ValueBool()),
		InfluxV2Enable:                  tools.BoolToString(d.InfluxV2Enabled.ValueBool()),
		InfluxV2Url:                     d.InfluxV2URL.ValueString(),
		InfluxV2Token:                   d.InfluxV2Token.ValueString(),
		InfluxV2Organization:            d.InfluxV2Organization.ValueString(),
		InfluxV2Bucket:                  d.InfluxV2Bucket.ValueString(),
		InfluxV2InsecureSkipVerify:      tools.BoolToString(d.InfluxV2InsecureSkipVerify.ValueBool()),
		InfluxV2Timeout:                 tools.Int64ToStringNegative(d.InfluxV2Timeout.ValueInt64()),
		DatadogEnable:                   tools.BoolToString(d.DatadogEnabled.ValueBool()),
		DatadogUrl:                      d.DatadogURL.ValueString(),
		DatadogApiKey:                   d.DatadogAPIKey.ValueString(),
		MqttEnable:                      tools.BoolToString(d.MQTTEnabled.ValueBool()),
		MqttTopicPrefix:                 d.MQTTTopicPrefix.ValueString(),
		MqttTopic:                       d.MQTTTopic.ValueString(),
		MqttServers:                     api.SelectedMapList(tools.SetToStringSlice(d.MQTTServers)),
		MqttInsecureSkipVerify:          tools.BoolToString(d.MQTTInsecureSkipVerify.ValueBool()),
		MqttClientId:                    d.MQTTClientID.ValueString(),
		MqttQos:                         api.SelectedMap(tools.Int64ToStringNegative(d.MQTTQoS.ValueInt64())),
		MqttRetain:                      tools.BoolToString(d.MQTTRetain.ValueBool()),
		MqttTimeout:                     tools.Int64ToStringNegative(d.MQTTTimeout.ValueInt64()),
		MqttUsername:                    d.MQTTUsername.ValueString(),
		MqttPassword:                    d.MQTTPassword.ValueString(),
		MqttLayout:                      api.SelectedMap(d.MQTTLayout.ValueString()),
		MqttDataFormat:                  api.SelectedMap(d.MQTTDataFormat.ValueString()),
		OpentelemetryEnable:             tools.BoolToString(d.OpentelemetryEnabled.ValueBool()),
		OpentelemetryServer:             d.OpentelemetryServer.ValueString(),
		OpentelemetryInsecureSkipVerify: tools.BoolToString(d.OpentelemetryInsecureSkipVerify.ValueBool()),
		OpentelemetryTimeout:            tools.Int64ToStringNegative(d.OpentelemetryTimeout.ValueInt64()),
		OpentelemetryCompression:        api.SelectedMap(d.OpentelemetryCompression.ValueString()),
		OpentelemetryHeaderName:         d.OpentelemetryHeaderName.ValueString(),
		OpentelemetryHeaderValue:        d.OpentelemetryHeaderValue.ValueString(),
	}, nil
}

func convertOutputStructToSchema(d *telegraf.Output) (*outputResourceModel, error) {
	return &outputResourceModel{
		InfluxEnabled:                   types.BoolValue(tools.StringToBool(d.InfluxEnable)),
		InfluxURL:                       types.StringValue(d.InfluxUrl),
		InfluxDatabase:                  types.StringValue(d.InfluxDatabase),
		InfluxTimeout:                   types.Int64Value(tools.StringToInt64(d.InfluxTimeout)),
		InfluxNamePrefix:                types.StringValue(d.InfluxNamePrefix),
		InfluxUsername:                  types.StringValue(d.InfluxUsername),
		InfluxPassword:                  types.StringValue(d.InfluxPassword),
		InfluxInsecureSkipVerify:        types.BoolValue(tools.StringToBool(d.InfluxInsecureSkipVerify)),
		GraphiteEnabled:                 types.BoolValue(tools.StringToBool(d.GraphiteEnable)),
		GraphiteServer:                  types.StringValue(d.GraphiteServer),
		GraphitePrefix:                  types.StringValue(d.GraphitePrefix),
		GraphiteTemplate:                types.StringValue(d.GraphiteTemplate),
		GraphiteTLS:                     types.BoolValue(!tools.StringToBool(d.GraphiteSslDisable)),
		GraphiteTLSVerify:               types.BoolValue(tools.StringToBool(d.GraphiteVerify)),
		GraphiteTagSupport:              types.BoolValue(tools.StringToBool(d.GraphiteTagSupport)),
		GraylogEnabled:                  types.BoolValue(tools.StringToBool(d.GraylogEnable)),
		GraylogServer:                   types.StringValue(d.GraylogServer),
		ElasticEnabled:                  types.BoolValue(tools.StringToBool(d.ElasticEnable)),
		ElasticURL:                      types.StringValue(d.ElasticUrl),
		ElasticUsername:                 types.StringValue(d.ElasticUsername),
		ElasticPassword:                 types.StringValue(d.ElasticPassword),
		ElasticTimeout:                  types.Int64Value(tools.StringToInt64(d.ElasticTimeout)),
		ElasticIndexName:                types.StringValue(d.ElasticIndexName),
		PrometheusEnabled:               types.BoolValue(tools.StringToBool(d.PrometheusEnable)),
		PrometheusPort:                  types.Int64Value(tools.StringToInt64(d.PrometheusListen)),
		PrometheusExclude:               tools.StringSliceToSet(d.PrometheusExclude),
		PrometheusStringAsLabel:         types.BoolValue(tools.StringToBool(d.PrometheusStringAsLabel)),
		InfluxV2Enabled:                 types.BoolValue(tools.StringToBool(d.InfluxV2Enable)),
		InfluxV2URL:                     types.StringValue(d.InfluxV2Url),
		InfluxV2Token:                   types.StringValue(d.InfluxV2Token),
		InfluxV2Organization:            types.StringValue(d.InfluxV2Organization),
		InfluxV2Bucket:                  types.StringValue(d.InfluxV2Bucket),
		InfluxV2InsecureSkipVerify:      types.BoolValue(tools.StringToBool(d.InfluxV2InsecureSkipVerify)),
		InfluxV2Timeout:                 types.Int64Value(tools.StringToInt64(d.InfluxV2Timeout)),
		DatadogEnabled:                  types.BoolValue(tools.StringToBool(d.DatadogEnable)),
		DatadogURL:                      types.StringValue(d.DatadogUrl),
		DatadogAPIKey:                   types.StringValue(d.DatadogApiKey),
		MQTTEnabled:                     types.BoolValue(tools.StringToBool(d.MqttEnable)),
		MQTTTopicPrefix:                 types.StringValue(d.MqttTopicPrefix),
		MQTTTopic:                       types.StringValue(d.MqttTopic),
		MQTTServers:                     tools.StringSliceToSet(d.MqttServers),
		MQTTInsecureSkipVerify:          types.BoolValue(tools.StringToBool(d.MqttInsecureSkipVerify)),
		MQTTClientID:                    types.StringValue(d.MqttClientId),
		MQTTQoS:                         types.Int64Value(tools.StringToInt64(string(d.MqttQos))),
		MQTTRetain:                      types.BoolValue(tools.StringToBool(d.MqttRetain)),
		MQTTTimeout:                     types.Int64Value(tools.StringToInt64(d.MqttTimeout)),
		MQTTUsername:                    types.StringValue(d.MqttUsername),
		MQTTPassword:                    types.StringValue(d.MqttPassword),
		MQTTLayout:                      types.StringValue(string(d.MqttLayout)),
		MQTTDataFormat:                  types.StringValue(string(d.MqttDataFormat)),
		OpentelemetryEnabled:            types.BoolValue(tools.StringToBool(d.OpentelemetryEnable)),
		OpentelemetryServer:             types.StringValue(d.OpentelemetryServer),
		OpentelemetryInsecureSkipVerify: types.BoolValue(tools.StringToBool(d.OpentelemetryInsecureSkipVerify)),
		OpentelemetryTimeout:            types.Int64Value(tools.StringToInt64(d.OpentelemetryTimeout)),
		OpentelemetryCompression:        types.StringValue(string(d.OpentelemetryCompression)),
		OpentelemetryHeaderName:         types.StringValue(d.OpentelemetryHeaderName),
		OpentelemetryHeaderValue:        types.StringValue(d.OpentelemetryHeaderValue),
		Id:                              types.StringValue(outputID),
	}, nil
}
