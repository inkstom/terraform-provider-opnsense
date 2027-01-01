package wireguard

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/wireguard"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// clientResourceModel describes the resource data model.
type clientResourceModel struct {
	Enabled       types.Bool   `tfsdk:"enabled"`
	Name          types.String `tfsdk:"name"`
	PublicKey     types.String `tfsdk:"public_key"`
	PSK           types.String `tfsdk:"psk"`
	ServerAddress types.String `tfsdk:"server_address"`
	ServerPort    types.Int64  `tfsdk:"server_port"`
	TunnelAddress types.Set    `tfsdk:"tunnel_address"`
	KeepAlive     types.Int64  `tfsdk:"keep_alive"`

	PrivateKey          types.String `tfsdk:"private_key"`
	PrivateKeyWO        types.String `tfsdk:"private_key_wo"`
	PrivateKeyWOVersion types.Int64  `tfsdk:"private_key_wo_version"`

	Id types.String `tfsdk:"id"`
}

func clientResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Client resources can be used to setup Wireguard clients.",

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this client config. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the client config.",
				Required:            true,
			},
			"public_key": schema.StringAttribute{
				MarkdownDescription: "Public key of this client config. Must be a 256-bit base64 string.",
				Required:            true,
			},
			"psk": schema.StringAttribute{
				MarkdownDescription: "Shared secret (PSK) for this peer. You can generate a key using `wg genpsk` on a client with WireGuard installed. Must be a 256-bit base64 string. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
				Default:             stringdefault.StaticString(""),
			},
			"server_address": schema.StringAttribute{
				MarkdownDescription: "The public IP address the endpoint listens to. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"server_port": schema.Int64Attribute{
				MarkdownDescription: "The port the endpoint listens to. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
			},
			"tunnel_address": schema.SetAttribute{
				MarkdownDescription: "List of addresses allowed to pass trough the tunnel adapter. Please use CIDR notation like `\"10.0.0.1/24\"`. Defaults to `[]`.",
				Required:            true,
				ElementType:         types.StringType,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
			},
			"keep_alive": schema.Int64Attribute{
				MarkdownDescription: "The persistent keepalive interval in seconds. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
			},
			"private_key": schema.StringAttribute{
				MarkdownDescription: "Private key of this peer, only used by the Peer generator. Please keep this key safe. Leave unset to keep the key stored in OPNsense out of Terraform and untouched; set `\"\"` to remove it. Conflicts with `private_key_wo`. OPNsense 26.7.3 and later.",
				Optional:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("private_key_wo")),
				},
			},
			"private_key_wo": schema.StringAttribute{
				MarkdownDescription: "Private key of this peer for the Peer generator, as a write-only value that Terraform never stores in the plan or state. Terraform only sends it when the resource is created or updated, so change `private_key_wo_version` to replace the key. Requires Terraform 1.11 or later and OPNsense 26.7.3 or later.",
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
			},
			"private_key_wo_version": schema.Int64Attribute{
				MarkdownDescription: "Any number; change it to send `private_key_wo` again and replace the key in OPNsense.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("private_key_wo")),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the client.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func clientDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Client resources can be used to setup Wireguard clients.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"enabled": dschema.BoolAttribute{
				MarkdownDescription: "Whether this client config is enabled.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the client config.",
				Computed:            true,
			},
			"public_key": schema.StringAttribute{
				MarkdownDescription: "Public key of this client config.",
				Computed:            true,
			},
			"psk": schema.StringAttribute{
				MarkdownDescription: "Shared secret (PSK) for this peer.",
				Computed:            true,
				Sensitive:           true,
			},
			"server_address": schema.StringAttribute{
				MarkdownDescription: "The public IP address the endpoint listens to.",
				Computed:            true,
			},
			"server_port": schema.Int64Attribute{
				MarkdownDescription: "The port the endpoint listens to.",
				Computed:            true,
			},
			"tunnel_address": schema.SetAttribute{
				MarkdownDescription: "List of addresses allowed to pass trough the tunnel adapter.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"keep_alive": schema.Int64Attribute{
				MarkdownDescription: "The persistent keepalive interval in seconds.",
				Computed:            true,
			},
			"private_key": dschema.StringAttribute{
				MarkdownDescription: "Private key of this peer stored for the Peer generator. OPNsense 26.7.3 and later.",
				Computed:            true,
				Sensitive:           true,
			},
			"private_key_wo":         dschema.StringAttribute{MarkdownDescription: "Always null; write-only in the resource.", Computed: true, Sensitive: true},
			"private_key_wo_version": dschema.Int64Attribute{MarkdownDescription: "Always null; only used by the resource.", Computed: true},
		},
	}
}

func convertClientSchemaToStruct(d *clientResourceModel) (*wireguard.Client, error) {
	// Parse 'TunnelAddress'
	var tunnelAddressList []string
	d.TunnelAddress.ElementsAs(context.Background(), &tunnelAddressList, false)

	// Null leaves the stored key alone; the write-only value wins when set.
	var privkey *string
	if !d.PrivateKeyWO.IsNull() {
		privkey = d.PrivateKeyWO.ValueStringPointer()
	} else if !d.PrivateKey.IsNull() {
		privkey = d.PrivateKey.ValueStringPointer()
	}

	return &wireguard.Client{
		PrivateKey:    privkey,
		Enabled:       tools.BoolToString(d.Enabled.ValueBool()),
		Name:          d.Name.ValueString(),
		PublicKey:     d.PublicKey.ValueString(),
		PSK:           d.PSK.ValueString(),
		ServerAddress: d.ServerAddress.ValueString(),
		ServerPort:    tools.Int64ToStringNegative(d.ServerPort.ValueInt64()),
		TunnelAddress: tunnelAddressList,
		KeepAlive:     tools.Int64ToStringNegative(d.KeepAlive.ValueInt64()),
	}, nil
}

func convertClientStructToSchema(d *wireguard.Client) (*clientResourceModel, error) {
	model := &clientResourceModel{
		Enabled:       types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:          types.StringValue(d.Name),
		PublicKey:     types.StringValue(d.PublicKey),
		PSK:           types.StringValue(d.PSK),
		ServerAddress: types.StringValue(d.ServerAddress),
		ServerPort:    types.Int64Value(tools.StringToInt64(d.ServerPort)),
		TunnelAddress: types.SetNull(types.StringType),
		KeepAlive:     types.Int64Value(tools.StringToInt64(d.KeepAlive)),
		PrivateKey:    types.StringValue(deref(d.PrivateKey)),
	}

	// Parse 'TunnelAddress'
	model.TunnelAddress = tools.StringSliceToSet(d.TunnelAddress)

	return model, nil
}

// mergeClientWriteOnly keeps private_key_wo_version, which OPNsense doesn't
// store, and keeps the stored key out of state unless private_key is set. On
// import (no name in prior yet) a stored key is read.
func mergeClientWriteOnly(prior, read *clientResourceModel) {
	if prior == nil {
		return
	}
	read.PrivateKeyWOVersion = prior.PrivateKeyWOVersion
	if prior.PrivateKey.IsNull() && (!prior.Name.IsNull() || read.PrivateKey.ValueString() == "") {
		read.PrivateKey = types.StringNull()
	}
}
