package unbound

import (
	"strings"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/unbound"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestConvertSettingsStatsBelowNxDomain(t *testing.T) {
	in := &unbound.SettingsMonad{}
	in.Unbound.General.Stats = "1"
	in.Unbound.Advanced.BelowNxDomain = "0"
	model, err := convertSettingsStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.General.EnableStatistics.ValueBool() || model.Advanced.BelowNxDomain.ValueBool() {
		t.Errorf("unexpected model: stats %v below_nxdomain %v", model.General.EnableStatistics, model.Advanced.BelowNxDomain)
	}
	out, err := convertSettingsSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.General.Stats != "1" || out.Advanced.BelowNxDomain != "0" {
		t.Errorf("round trip mismatch: stats %q belownxdomain %q", out.General.Stats, out.Advanced.BelowNxDomain)
	}

	// Unset (unknown) values are sent empty, so the client omits them.
	model.General.EnableStatistics = types.BoolUnknown()
	model.Advanced.BelowNxDomain = types.BoolUnknown()
	out, err = convertSettingsSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.General.Stats != "" || out.Advanced.BelowNxDomain != "" {
		t.Errorf("unset values sent: stats %q belownxdomain %q", out.General.Stats, out.Advanced.BelowNxDomain)
	}
}

// Unset safesearch_providers is left out of the request; [] clears it. OPNsense
// before 26.7.11 has no such field and reads back as [].
func TestConvertSettingsSafeSearchProviders(t *testing.T) {
	model, err := convertSettingsStructToSchema(&unbound.SettingsMonad{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.General.SafeSearchProviders.IsNull() || len(model.General.SafeSearchProviders.Elements()) != 0 {
		t.Fatalf("missing field read as %v, want []", model.General.SafeSearchProviders)
	}
	for _, tc := range []struct {
		in   types.Set
		want []string
	}{
		{types.SetUnknown(types.StringType), nil},
		{types.SetNull(types.StringType), nil},
		{types.SetValueMust(types.StringType, nil), []string{}},
		{types.SetValueMust(types.StringType, []attr.Value{types.StringValue("bing")}), []string{"bing"}},
	} {
		model.General.SafeSearchProviders = tc.in
		out, err := convertSettingsSchemaToStruct(model)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got := out.General.SafeSearchProviders
		if (got == nil) != (tc.want == nil) || (got != nil && strings.Join(*got, ",") != strings.Join(tc.want, ",")) {
			t.Errorf("%v sent as %v, want %v", tc.in, got, tc.want)
		}
	}
}
