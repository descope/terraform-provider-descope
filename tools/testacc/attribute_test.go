package testacc

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckAttributeIsSet(t *testing.T) {
	r := &Resource{Type: "auth_access_rule", ID: "test"}
	assert.NotPanics(t, func() { r.Check(map[string]any{"id": AttributeIsSet, "conditions.0.key": AttributeIsSet}) })
	assert.PanicsWithValue(t, "AttributeIsSet passes for expire_time even when the server leaves it out, since the number and bool setters fall back to 0 and false: check its value or use AttributeMatchesPattern", func() {
		r.Check(map[string]any{"expire_time": AttributeIsSet})
	})
	assert.Panics(t, func() { r.Check(map[string]any{"enabled": AttributeIsSet}) })
}
