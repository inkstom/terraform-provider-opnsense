package tools

import (
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Settings singleton attributes: Optional+Computed with UseStateForUnknown, so
// unset keeps the firewall's current value.
const keep = " Unset keeps the current value."

func KeepBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
}

func KeepInt(desc string, v ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, Validators: v}
}

func KeepString(desc string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: v}
}

func KeepSet(desc string, v ...validator.Set) schema.SetAttribute {
	return schema.SetAttribute{MarkdownDescription: desc + keep, ElementType: types.StringType, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}, Validators: v}
}

// OptBool is an Optional bool with a static default, named in the description.
func OptBool(desc string, def bool) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: desc + " Defaults to `" + strconv.FormatBool(def) + "`.",
		Optional: true, Computed: true, Default: booldefault.StaticBool(def)}
}

func Sensitive(a schema.StringAttribute) schema.StringAttribute {
	a.Sensitive = true
	return a
}

// SingletonID is the computed id attribute of a settings singleton.
func SingletonID(id string) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: "Always `" + id + "`.", Computed: true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
}

// IntOrEmpty sends a null or unknown Int64 as "" (the API's empty value).
func IntOrEmpty(v types.Int64) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return Int64ToString(v.ValueInt64())
}

// BoolOrEmpty sends a null or unknown Bool as "" (the API's empty value).
func BoolOrEmpty(v types.Bool) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return BoolToString(v.ValueBool())
}
