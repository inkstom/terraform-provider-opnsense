package telegraf

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/telegraf"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const inputID = "telegraf_input"

type inputResourceModel struct {
	CPU                      types.Bool   `tfsdk:"cpu"`
	CPUPerCPU                types.Bool   `tfsdk:"cpu_per_cpu"`
	CPUTotal                 types.Bool   `tfsdk:"cpu_total"`
	CollectCPUTime           types.Bool   `tfsdk:"collect_cpu_time"`
	Disk                     types.Bool   `tfsdk:"disk"`
	DiskMountPoints          types.String `tfsdk:"disk_mount_points"`
	DiskIgnoreFS             types.Set    `tfsdk:"disk_ignore_fs"`
	DiskIo                   types.Bool   `tfsdk:"disk_io"`
	InternetSpeed            types.Bool   `tfsdk:"internet_speed"`
	InternetSpeedSaving      types.Bool   `tfsdk:"internet_speed_saving"`
	InternetSpeedInterval    types.Int64  `tfsdk:"internet_speed_interval"`
	Mem                      types.Bool   `tfsdk:"mem"`
	Processes                types.Bool   `tfsdk:"processes"`
	Swap                     types.Bool   `tfsdk:"swap"`
	System                   types.Bool   `tfsdk:"system"`
	Network                  types.Bool   `tfsdk:"network"`
	Pf                       types.Bool   `tfsdk:"pf"`
	Ping                     types.Bool   `tfsdk:"ping"`
	PingCount                types.Int64  `tfsdk:"ping_count"`
	PingHosts                types.Set    `tfsdk:"ping_hosts"`
	Ping6                    types.Bool   `tfsdk:"ping6"`
	Ping6Count               types.Int64  `tfsdk:"ping6_count"`
	Ping6Hosts               types.Set    `tfsdk:"ping6_hosts"`
	Haproxy                  types.Bool   `tfsdk:"haproxy"`
	Zfs                      types.Bool   `tfsdk:"zfs"`
	Ntpq                     types.Bool   `tfsdk:"ntpq"`
	NtpqDNSLookup            types.Bool   `tfsdk:"ntpq_dns_lookup"`
	IntrusionDetectionAlerts types.Bool   `tfsdk:"intrusion_detection_alerts"`
	Unbound                  types.Bool   `tfsdk:"unbound"`
	Apcupsd                  types.Bool   `tfsdk:"apcupsd"`
	ApcupsdServer            types.String `tfsdk:"apcupsd_server"`

	Id types.String `tfsdk:"id"`
}

func inputResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Telegraf input plugins (Services > Telegraf > Input). Requires the `os-telegraf` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"telegraf_input\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"cpu":                        tools.KeepBool("Read metrics about CPU usage."),
			"cpu_per_cpu":                tools.KeepBool("Whether to report Per-CPU stats or not."),
			"cpu_total":                  tools.KeepBool("Whether to report total system CPU stats or not."),
			"collect_cpu_time":           tools.KeepBool("If true, collect raw CPU time metrics."),
			"disk":                       tools.KeepBool("Read metrics about disk usage by mount point."),
			"disk_mount_points":          tools.KeepString("By default, Telegraf gather stats for all mountpoints. Setting mountpoints will restrict the stats to the specified mountpoints. The plugin renders the value as a single entry (`mount_points = [\"<value>\"]`), so set one mount point; a comma-separated list is not split."),
			"disk_ignore_fs":             tools.KeepSet("Ignore some mountpoints by filesystem type. For example (dev)tmpfs (usually present on /run, /var/run, /dev/shm or /dev)."),
			"disk_io":                    tools.KeepBool("Read metrics about disk IO by device."),
			"internet_speed":             tools.KeepBool("Enable the collection of data about the internet speed on the system."),
			"internet_speed_saving":      tools.KeepBool("Not recommended if speed tests work. Reduces memory and computation needs, but accuracy is compromised at connections above 30Mbps."),
			"internet_speed_interval":    tools.KeepInt("Default internet speed test interval in seconds. `-1` leaves it empty."),
			"mem":                        tools.KeepBool("Read metrics about memory usage."),
			"processes":                  tools.KeepBool("Get the number of processes and group them by status."),
			"swap":                       tools.KeepBool("Read metrics about swap memory usage."),
			"system":                     tools.KeepBool("Read metrics about system load and uptime."),
			"network":                    tools.KeepBool("Read network interface metrics."),
			"pf":                         tools.KeepBool("Read PF values via pfctl."),
			"ping":                       tools.KeepBool("Ping hosts using IPv4 and measure the metrics."),
			"ping_count":                 tools.KeepInt("Number of ping packets to send per interval. Corresponds to the \"-c\" option of the ping command. `-1` leaves it empty."),
			"ping_hosts":                 tools.KeepSet("Set the hosts to ping using IPv4 in a CSV list."),
			"ping6":                      tools.KeepBool("Ping hosts using IPv6 and measure the metrics."),
			"ping6_count":                tools.KeepInt("Number of ping packets to send per interval. Corresponds to the \"-c\" option of the ping command. `-1` leaves it empty."),
			"ping6_hosts":                tools.KeepSet("Set the hosts to ping using IPv6 in a CSV list."),
			"haproxy":                    tools.KeepBool("Enable the collection of HAProxy statistics."),
			"zfs":                        tools.KeepBool("Enable the collection of ZFS statistics."),
			"ntpq":                       tools.KeepBool("Enable the collection of NTP query metrics."),
			"ntpq_dns_lookup":            tools.KeepBool("Can increase metric gather times."),
			"intrusion_detection_alerts": tools.KeepBool("Requires intrusion detection alerts are stored locally."),
			"unbound":                    tools.KeepBool("Enable the collection of Unbound metrics."),
			"apcupsd":                    tools.KeepBool("Enable the collection of apcupsd metrics."),
			"apcupsd_server":             tools.KeepString("IP address or hostname of the apcupsd net information server. Default address is 127.0.0.1."),
			"id":                         schema.StringAttribute{Computed: true, MarkdownDescription: "Always `telegraf_input`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertInputSchemaToStruct(d *inputResourceModel) (*telegraf.Input, error) {
	return &telegraf.Input{
		Cpu:                      tools.BoolToString(d.CPU.ValueBool()),
		CpuPerCpu:                tools.BoolToString(d.CPUPerCPU.ValueBool()),
		CpuTotalCpu:              tools.BoolToString(d.CPUTotal.ValueBool()),
		CollectCpuTime:           tools.BoolToString(d.CollectCPUTime.ValueBool()),
		Disk:                     tools.BoolToString(d.Disk.ValueBool()),
		DiskMountPoints:          d.DiskMountPoints.ValueString(),
		DiskIgnoreFs:             api.SelectedMapList(tools.SetToStringSlice(d.DiskIgnoreFS)),
		DiskIo:                   tools.BoolToString(d.DiskIo.ValueBool()),
		InternetSpeed:            tools.BoolToString(d.InternetSpeed.ValueBool()),
		InternetSpeedSaving:      tools.BoolToString(d.InternetSpeedSaving.ValueBool()),
		InternetSpeedInterval:    tools.Int64ToStringNegative(d.InternetSpeedInterval.ValueInt64()),
		Mem:                      tools.BoolToString(d.Mem.ValueBool()),
		Processes:                tools.BoolToString(d.Processes.ValueBool()),
		Swap:                     tools.BoolToString(d.Swap.ValueBool()),
		System:                   tools.BoolToString(d.System.ValueBool()),
		Network:                  tools.BoolToString(d.Network.ValueBool()),
		Pf:                       tools.BoolToString(d.Pf.ValueBool()),
		Ping:                     tools.BoolToString(d.Ping.ValueBool()),
		PingCount:                tools.Int64ToStringNegative(d.PingCount.ValueInt64()),
		PingHosts:                api.SelectedMapList(tools.SetToStringSlice(d.PingHosts)),
		Ping6:                    tools.BoolToString(d.Ping6.ValueBool()),
		Ping6Count:               tools.Int64ToStringNegative(d.Ping6Count.ValueInt64()),
		Ping6Hosts:               api.SelectedMapList(tools.SetToStringSlice(d.Ping6Hosts)),
		Haproxy:                  tools.BoolToString(d.Haproxy.ValueBool()),
		Zfs:                      tools.BoolToString(d.Zfs.ValueBool()),
		Ntpq:                     tools.BoolToString(d.Ntpq.ValueBool()),
		NtpqDnsLookup:            tools.BoolToString(d.NtpqDNSLookup.ValueBool()),
		IntrusionDetectionAlerts: tools.BoolToString(d.IntrusionDetectionAlerts.ValueBool()),
		Unbound:                  tools.BoolToString(d.Unbound.ValueBool()),
		Apcupsd:                  tools.BoolToString(d.Apcupsd.ValueBool()),
		ApcupsdServer:            d.ApcupsdServer.ValueString(),
	}, nil
}

func convertInputStructToSchema(d *telegraf.Input) (*inputResourceModel, error) {
	return &inputResourceModel{
		CPU:                      types.BoolValue(tools.StringToBool(d.Cpu)),
		CPUPerCPU:                types.BoolValue(tools.StringToBool(d.CpuPerCpu)),
		CPUTotal:                 types.BoolValue(tools.StringToBool(d.CpuTotalCpu)),
		CollectCPUTime:           types.BoolValue(tools.StringToBool(d.CollectCpuTime)),
		Disk:                     types.BoolValue(tools.StringToBool(d.Disk)),
		DiskMountPoints:          types.StringValue(d.DiskMountPoints),
		DiskIgnoreFS:             tools.StringSliceToSet(d.DiskIgnoreFs),
		DiskIo:                   types.BoolValue(tools.StringToBool(d.DiskIo)),
		InternetSpeed:            types.BoolValue(tools.StringToBool(d.InternetSpeed)),
		InternetSpeedSaving:      types.BoolValue(tools.StringToBool(d.InternetSpeedSaving)),
		InternetSpeedInterval:    types.Int64Value(tools.StringToInt64(d.InternetSpeedInterval)),
		Mem:                      types.BoolValue(tools.StringToBool(d.Mem)),
		Processes:                types.BoolValue(tools.StringToBool(d.Processes)),
		Swap:                     types.BoolValue(tools.StringToBool(d.Swap)),
		System:                   types.BoolValue(tools.StringToBool(d.System)),
		Network:                  types.BoolValue(tools.StringToBool(d.Network)),
		Pf:                       types.BoolValue(tools.StringToBool(d.Pf)),
		Ping:                     types.BoolValue(tools.StringToBool(d.Ping)),
		PingCount:                types.Int64Value(tools.StringToInt64(d.PingCount)),
		PingHosts:                tools.StringSliceToSet(d.PingHosts),
		Ping6:                    types.BoolValue(tools.StringToBool(d.Ping6)),
		Ping6Count:               types.Int64Value(tools.StringToInt64(d.Ping6Count)),
		Ping6Hosts:               tools.StringSliceToSet(d.Ping6Hosts),
		Haproxy:                  types.BoolValue(tools.StringToBool(d.Haproxy)),
		Zfs:                      types.BoolValue(tools.StringToBool(d.Zfs)),
		Ntpq:                     types.BoolValue(tools.StringToBool(d.Ntpq)),
		NtpqDNSLookup:            types.BoolValue(tools.StringToBool(d.NtpqDnsLookup)),
		IntrusionDetectionAlerts: types.BoolValue(tools.StringToBool(d.IntrusionDetectionAlerts)),
		Unbound:                  types.BoolValue(tools.StringToBool(d.Unbound)),
		Apcupsd:                  types.BoolValue(tools.StringToBool(d.Apcupsd)),
		ApcupsdServer:            types.StringValue(d.ApcupsdServer),
		Id:                       types.StringValue(inputID),
	}, nil
}
