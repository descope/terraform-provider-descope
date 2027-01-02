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

func TestCheckFallbackValue(t *testing.T) {
	e := &Resource{Type: "engine", ID: "test"}
	assert.PanicsWithValue(t, "checking created_time for 0 passes even when the server leaves it out, since the number and bool setters fall back to 0 and false: check for a value other than 0 or false that the server actually returns, for example with AttributeMatchesPattern", func() {
		e.Check(map[string]any{"created_time": "0"})
	})
	assert.Panics(t, func() { e.Check(map[string]any{"created_time": 0}) })
	assert.NotPanics(t, func() { e.Check(map[string]any{"created_time": AttributeMatchesPattern(`^[1-9][0-9]*$`)}) })

	r := &Resource{Type: "auth_access_rule", ID: "test"}
	assert.NotPanics(t, func() { r.Check(map[string]any{"expire_time": 0, "enabled": false, "conditions.0.values.0": "0"}) })
}
