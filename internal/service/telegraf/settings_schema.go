package telegraf

import (
	"github.com/browningluke/opnsense-go/pkg/telegraf"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "telegraf_settings"

type settingsResourceModel struct {
	Enabled           types.Bool   `tfsdk:"enabled"`
	RunAsRoot         types.Bool   `tfsdk:"run_as_root"`
	Interval          types.Int64  `tfsdk:"interval"`
	RoundInterval     types.Bool   `tfsdk:"round_interval"`
	MetricBatchSize   types.Int64  `tfsdk:"metric_batch_size"`
	MetricBufferLimit types.Int64  `tfsdk:"metric_buffer_limit"`
	CollectionJitter  types.Int64  `tfsdk:"collection_jitter"`
	FlushInterval     types.Int64  `tfsdk:"flush_interval"`
	FlushJitter       types.Int64  `tfsdk:"flush_jitter"`
	Hostname          types.String `tfsdk:"hostname"`
	OmitHostname      types.Bool   `tfsdk:"omit_hostname"`
	Quiet             types.Bool   `tfsdk:"quiet"`
	Debug             types.Bool   `tfsdk:"debug"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Telegraf general settings (Services > Telegraf > General). Requires the `os-telegraf` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"telegraf_settings\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":             tools.KeepBool("This will activate the telegraf agent."),
			"run_as_root":         tools.KeepBool("This will start the process with wheel group and root user permission. Please use this with care, currently only needed for Unbound and Suricata."),
			"interval":            tools.KeepInt("Default data collection interval for all inputs in seconds."),
			"round_interval":      tools.KeepBool("Rounds collection interval to 'interval', e.g. if interval=\"10s\" then always collect on :00, :10, :20, etc."),
			"metric_batch_size":   tools.KeepInt("Telegraf will send metrics to outputs in batches of at most metric_batch_size metrics. This controls the size of writes that Telegraf sends to output plugins."),
			"metric_buffer_limit": tools.KeepInt("For failed writes, Telegraf will cache metric_buffer_limit metrics for each output, and will flush this buffer on a successful write."),
			"collection_jitter":   tools.KeepInt("Collection jitter is used to jitter the collection by a random amount. Each plugin will sleep for a random time within jitter before collecting. Input value are seconds."),
			"flush_interval":      tools.KeepInt("Default flushing interval for all outputs. You should not set this below interval."),
			"flush_jitter":        tools.KeepInt("Jitter the flush interval by a random amount. This is primarily to avoid large write spikes for users running a large number of telegraf instances."),
			"hostname":            tools.KeepString("Override default hostname, if empty use system hostname."),
			"omit_hostname":       tools.KeepBool("If set to true, do no set the \"host\" tag in the Telegraf agent."),
			"quiet":               tools.KeepBool("Log only error level messages."),
			"debug":               tools.KeepBool("Log at debug level."),
			"id":                  schema.StringAttribute{Computed: true, MarkdownDescription: "Always `telegraf_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*telegraf.General, error) {
	return &telegraf.General{
		Enabled:           tools.BoolToString(d.Enabled.ValueBool()),
		WheelGroup:        tools.BoolToString(d.RunAsRoot.ValueBool()),
		Interval:          tools.Int64ToStringNegative(d.Interval.ValueInt64()),
		RoundInterval:     tools.BoolToString(d.RoundInterval.ValueBool()),
		MetricBatchSize:   tools.Int64ToStringNegative(d.MetricBatchSize.ValueInt64()),
		MetricBufferLimit: tools.Int64ToStringNegative(d.MetricBufferLimit.ValueInt64()),
		CollectionJitter:  tools.Int64ToStringNegative(d.CollectionJitter.ValueInt64()),
		FlushInterval:     tools.Int64ToStringNegative(d.FlushInterval.ValueInt64()),
		FlushJitter:       tools.Int64ToStringNegative(d.FlushJitter.ValueInt64()),
		Hostname:          d.Hostname.ValueString(),
		OmitHostname:      tools.BoolToString(d.OmitHostname.ValueBool()),
		Quiet:             tools.BoolToString(d.Quiet.ValueBool()),
		Debug:             tools.BoolToString(d.Debug.ValueBool()),
	}, nil
}

func convertSettingsStructToSchema(d *telegraf.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:           types.BoolValue(tools.StringToBool(d.Enabled)),
		RunAsRoot:         types.BoolValue(tools.StringToBool(d.WheelGroup)),
		Interval:          types.Int64Value(tools.StringToInt64(d.Interval)),
		RoundInterval:     types.BoolValue(tools.StringToBool(d.RoundInterval)),
		MetricBatchSize:   types.Int64Value(tools.StringToInt64(d.MetricBatchSize)),
		MetricBufferLimit: types.Int64Value(tools.StringToInt64(d.MetricBufferLimit)),
		CollectionJitter:  types.Int64Value(tools.StringToInt64(d.CollectionJitter)),
		FlushInterval:     types.Int64Value(tools.StringToInt64(d.FlushInterval)),
		FlushJitter:       types.Int64Value(tools.StringToInt64(d.FlushJitter)),
		Hostname:          types.StringValue(d.Hostname),
		OmitHostname:      types.BoolValue(tools.StringToBool(d.OmitHostname)),
		Quiet:             types.BoolValue(tools.StringToBool(d.Quiet)),
		Debug:             types.BoolValue(tools.StringToBool(d.Debug)),
		Id:                types.StringValue(settingsID),
	}, nil
}
