package caddy

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func optString(desc, def string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: desc + " Defaults to `\"" + def + "\"`.",
		Optional:            true,
		Computed:            true,
		Default:             stringdefault.StaticString(def),
		Validators:          v,
	}
}

// optInt is an optional number with no default: null leaves it empty in OPNsense.
func optInt(desc string) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc, Optional: true}
}

func stringValues(def []string) []attr.Value {
	vals := make([]attr.Value, len(def))
	for i, d := range def {
		vals[i] = types.StringValue(d)
	}
	return vals
}

func optSet(desc string, def ...string) schema.SetAttribute {
	return schema.SetAttribute{
		MarkdownDescription: desc,
		ElementType:         types.StringType,
		Optional:            true,
		Computed:            true,
		Default:             setdefault.StaticValue(types.SetValueMust(types.StringType, stringValues(def))),
	}
}

// Settings attributes: unset keeps the firewall's current value.

func keepInt(desc string) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc + " `-1` leaves it empty. Unset keeps the current value.", Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
}

func keepSet(desc string, v ...validator.Set) schema.SetAttribute {
	return schema.SetAttribute{MarkdownDescription: desc + " Unset keeps the current value.", ElementType: types.StringType, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}, Validators: v}
}

// stringOr sends def when the value is unset, for fields OPNsense requires
// but older versions don't have (so the attribute can't carry a static default).
func stringOr(v types.String, def string) string {
	if v.IsNull() || v.IsUnknown() || v.ValueString() == "" {
		return def
	}
	return v.ValueString()
}

// toWire and fromWire translate option fields whose stored key is a number
// ("0", "1") to the names the GUI shows, so configs read as `protocol = "http"`.
func toWire(m map[string]string, v string) string {
	if w, ok := m[v]; ok {
		return w
	}
	return v
}

func fromWire(m map[string]string, w string) string {
	for k, v := range m {
		if v == w {
			return k
		}
	}
	return w
}
