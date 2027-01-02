package haproxy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestXKeys(t *testing.T) {
	for tf, wire := range map[string]string{"1": "x1", "0": "x0", "-1": "x-1", "all": "all", "odd": "odd", "": ""} {
		assert.Equal(t, wire, toXKey(tf))
		assert.Equal(t, tf, fromXKey(wire))
	}
	assert.Equal(t, "xylophone", fromXKey("xylophone"), "only x plus a number is a numeric key")
	assert.Equal(t, []string{"x0", "all"}, toXKeys([]string{"0", "all"}))
	assert.Equal(t, []string{"0", "all"}, fromXKeys([]string{"x0", "all"}))
}
