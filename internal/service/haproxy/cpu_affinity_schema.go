package haproxy

import (
	"strconv"
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// OPNsense stores numeric option keys with an "x" prefix (thread "x1", CPU
// "x0", redispatch "x-1"); Terraform uses the bare number.
func toXKey(v string) string {
	if _, err := strconv.Atoi(v); err == nil {
		return "x" + v
	}
	return v
}

func fromXKey(k string) string {
	if n, ok := strings.CutPrefix(k, "x"); ok {
		if _, err := strconv.Atoi(n); err == nil {
			return n
		}
	}
	return k
}

func toXKeys(vs []string) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = toXKey(v)
	}
	return out
}

func fromXKeys(ks []string) []string {
	out := make([]string, len(ks))
	for i, k := range ks {
		out[i] = fromXKey(k)
	}
	return out
}

type cpuAffinityResourceModel struct {
	Enabled  types.Bool   `tfsdk:"enabled"`
	Name     types.String `tfsdk:"name"`
	ThreadID types.String `tfsdk:"thread_id"`
	CPUIDs   types.Set    `tfsdk:"cpu_ids"`

	Id types.String `tfsdk:"id"`
}

func cpuAffinityResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A HAProxy CPU affinity rule (Services > HAProxy > Settings > Advanced > CPU Affinity Rules): binds HAProxy threads to CPUs with `cpu-map`. Requires the `os-haproxy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this CPU affinity rule. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Choose a name for this CPU affinity rule.",
				Required:            true,
			},
			"thread_id": schema.StringAttribute{
				MarkdownDescription: "Thread ID that should bind to a specific CPU set. Any thread IDs above nbthread are ignored. One of `all`, `odd`, `even` or a thread number from `1` to `63`.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf("all", "odd", "even", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25", "26", "27", "28", "29", "30", "31", "32", "33", "34", "35", "36", "37", "38", "39", "40", "41", "42", "43", "44", "45", "46", "47", "48", "49", "50", "51", "52", "53", "54", "55", "56", "57", "58", "59", "60", "61", "62", "63")},
			},
			"cpu_ids": schema.SetAttribute{
				MarkdownDescription: "Bind the process/thread ID to this CPU. Each one of `all`, `odd`, `even` or a CPU number from `0` to `63`.",
				ElementType:         types.StringType,
				Required:            true,
				Validators:          []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(stringvalidator.OneOf("all", "odd", "even", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25", "26", "27", "28", "29", "30", "31", "32", "33", "34", "35", "36", "37", "38", "39", "40", "41", "42", "43", "44", "45", "46", "47", "48", "49", "50", "51", "52", "53", "54", "55", "56", "57", "58", "59", "60", "61", "62", "63"))},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the CPU affinity rule.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertCpuAffinitySchemaToStruct(d *cpuAffinityResourceModel) (*haproxy.Cpu, error) {
	return &haproxy.Cpu{
		Enabled:  tools.BoolToString(d.Enabled.ValueBool()),
		Name:     d.Name.ValueString(),
		ThreadID: api.SelectedMap(toXKey(d.ThreadID.ValueString())),
		CPUID:    api.SelectedMapList(toXKeys(tools.SetToStringSlice(d.CPUIDs))),
	}, nil
}

func convertCpuAffinityStructToSchema(d *haproxy.Cpu) (*cpuAffinityResourceModel, error) {
	return &cpuAffinityResourceModel{
		Enabled:  types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:     types.StringValue(d.Name),
		ThreadID: types.StringValue(fromXKey(d.ThreadID.String())),
		CPUIDs:   tools.StringSliceToSet(fromXKeys(d.CPUID)),
	}, nil
}
