package nginx

import (
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func optString(desc, def string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `" + strconv.Quote(def) + "`.",
		Optional: true, Computed: true, Default: stringdefault.StaticString(def), Validators: v}
}

// optInt is an optional number with no default: null leaves it empty in OPNsense.
func optInt(desc string, v ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc, Optional: true, Validators: v}
}

func optIntDefault(desc string, def int64, v ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc + " Defaults to `" + strconv.FormatInt(def, 10) + "`.",
		Optional: true, Computed: true, Default: int64default.StaticInt64(def), Validators: v}
}

func optSet(desc string, def ...string) schema.SetAttribute {
	return optSetV(desc, def)
}

func optSetV(desc string, def []string, v ...validator.Set) schema.SetAttribute {
	vals := make([]attr.Value, len(def))
	for i, d := range def {
		vals[i] = types.StringValue(d)
	}
	if len(def) > 0 {
		desc += " Defaults to `[\"" + strings.Join(def, "\", \"") + "\"]`."
	}
	return schema.SetAttribute{MarkdownDescription: desc, ElementType: types.StringType, Optional: true, Computed: true,
		Default: setdefault.StaticValue(types.SetValueMust(types.StringType, vals)), Validators: v}
}
