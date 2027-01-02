package validators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestIPValidators(t *testing.T) {
	cases := []struct {
		v     validator.String
		value string
		ok    bool
	}{
		{CIDR(), "192.168.0.0/24", true},
		{CIDR(), "192.168.0.1/24", true},
		{CIDR(), "2001:db8::/64", true},
		{CIDR(), "", true},
		{CIDR(), "192.168.0.1", false},
		{CIDR(), "192.168.0.0/33", false},
		{CIDR(), "999.1.1.1/24", false},
		{CIDR(), "not-a-network", false},
		{IpOrCIDR(), "192.168.0.1", true},
		{IpOrCIDR(), "2001:db8::1", true},
		{IpOrCIDR(), "10.0.0.0/8", true},
		{IpOrCIDR(), "", true},
		{IpOrCIDR(), "10.0.0.256", false},
		{IpOrCIDR(), "host.example.com", false},
	}
	for _, c := range cases {
		resp := &validator.StringResponse{}
		c.v.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("x"), ConfigValue: types.StringValue(c.value)}, resp)
		if got := !resp.Diagnostics.HasError(); got != c.ok {
			t.Errorf("%s(%q): ok=%v, want %v", c.v.Description(context.Background()), c.value, got, c.ok)
		}
	}
}
