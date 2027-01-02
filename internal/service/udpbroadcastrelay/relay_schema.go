package udpbroadcastrelay

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/udpbroadcastrelay"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type relayResourceModel struct {
	Enabled            types.Bool   `tfsdk:"enabled"`
	Interfaces         types.Set    `tfsdk:"interfaces"`
	MulticastAddresses types.Set    `tfsdk:"multicast_addresses"`
	SourceAddress      types.String `tfsdk:"source_address"`
	ListenPort         types.Int64  `tfsdk:"listen_port"`
	InstanceID         types.Int64  `tfsdk:"instance_id"`
	UseTTLForID        types.Bool   `tfsdk:"use_ttl_for_id"`
	Description        types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func relayResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A UDP broadcast relay instance (Services > UDP Broadcast Relay). Requires the `os-udpbroadcastrelay` plugin. " +
			"OPNsense starts, restarts or stops the relay process on every change.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable or disable this udp relay. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"interfaces": schema.SetAttribute{
				MarkdownDescription: "Relay interfaces. At least two interfaces must be selected. Interface identifiers such as `lan` or `opt1`.",
				ElementType:         types.StringType,
				Required:            true,
				Validators:          []validator.Set{setvalidator.SizeAtLeast(2)},
			},
			"multicast_addresses": schema.SetAttribute{
				MarkdownDescription: "Multicast addresses to use on this port when relaying multicast packets, e.g. Sonos is `239.255.255.250`. Defaults to `[]`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"source_address": schema.StringAttribute{
				MarkdownDescription: "The relay will use this as the source address for packets leaving the interface. " +
					"The special values of `1.1.1.1` and `1.1.1.2` mean for the relayed packet to use the outgoing interface's address as the source IP address. " +
					"`1.1.1.1` also means use the original packet's destination port as the new source port for the relayed packet. " +
					"`1.1.1.2` means keep the source port unaltered from the original. Chromecast users should use `1.1.1.1`. Defaults to `\"\"`.",
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(""),
			},
			"listen_port": schema.Int64Attribute{
				MarkdownDescription: "Port where the relay will listen for packets to relay, e.g. Sonos is port `1900`. Only one relay can use a port.",
				Required:            true,
				Validators:          []validator.Int64{int64validator.Between(1, 65535)},
			},
			"instance_id": schema.Int64Attribute{
				MarkdownDescription: "Each relay instance requires a unique ID. Valid values are `1` to `63`.",
				Required:            true,
				Validators:          []validator.Int64{int64validator.Between(1, 63)},
			},
			"use_ttl_for_id": schema.BoolAttribute{
				MarkdownDescription: "Use the ID to set the TTL value of the packet (original method) rather than DSCP. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Brief description of this udp relay. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the relay.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertRelaySchemaToStruct(d *relayResourceModel) (*udpbroadcastrelay.Relay, error) {
	return &udpbroadcastrelay.Relay{
		Enabled:          tools.BoolToString(d.Enabled.ValueBool()),
		Interfaces:       api.SelectedMapList(tools.SetToStringSlice(d.Interfaces)),
		MulticastAddress: api.SelectedMapList(tools.SetToStringSlice(d.MulticastAddresses)),
		SourceAddress:    d.SourceAddress.ValueString(),
		ListenPort:       tools.Int64ToString(d.ListenPort.ValueInt64()),
		InstanceID:       tools.Int64ToString(d.InstanceID.ValueInt64()),
		RevertTTL:        tools.BoolToString(d.UseTTLForID.ValueBool()),
		Description:      d.Description.ValueString(),
	}, nil
}

func convertRelayStructToSchema(d *udpbroadcastrelay.Relay) (*relayResourceModel, error) {
	return &relayResourceModel{
		Enabled:            types.BoolValue(tools.StringToBool(d.Enabled)),
		Interfaces:         tools.StringSliceToSet(d.Interfaces),
		MulticastAddresses: tools.StringSliceToSet(d.MulticastAddress),
		SourceAddress:      types.StringValue(d.SourceAddress),
		ListenPort:         types.Int64Value(tools.StringToInt64(d.ListenPort)),
		InstanceID:         types.Int64Value(tools.StringToInt64(d.InstanceID)),
		UseTTLForID:        types.BoolValue(tools.StringToBool(d.RevertTTL)),
		Description:        types.StringValue(d.Description),
	}, nil
}
