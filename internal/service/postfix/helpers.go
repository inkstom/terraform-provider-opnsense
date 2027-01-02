package postfix

import (
	"regexp"

	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Settings attributes: unset keeps the firewall's current value.
const keep = " Unset keeps the current value."

func keepBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
}

func keepInt(desc string, v ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, Validators: v}
}

func keepString(desc string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: v}
}

func keepSet(desc string, v ...validator.Set) schema.SetAttribute {
	return schema.SetAttribute{MarkdownDescription: desc + keep, ElementType: types.StringType, Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}, Validators: v}
}

func sensitive(a schema.StringAttribute) schema.StringAttribute {
	a.Sensitive = true
	return a
}

func optBool(desc string, def bool) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: desc + " Defaults to `" + strconv.FormatBool(def) + "`.",
		Optional: true, Computed: true, Default: booldefault.StaticBool(def)}
}

func optString(desc string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `\"\"`.",
		Optional: true, Computed: true, Default: stringdefault.StaticString(""), Validators: v}
}

// oneAddress guards single-address map values: OPNsense stores them as a
// comma list, but Postfix BCC and canonical maps take one address.
var oneAddress = stringvalidator.RegexMatches(regexp.MustCompile(`^[^,]+$`), "must be a single address")
