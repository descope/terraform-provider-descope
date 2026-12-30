package settings

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/assert"
)

func TestSessionSettingsRestoreLastTenant(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &SessionSettingsModel{RestoreLastTenant: boolattr.Value(true)}
	assert.Equal(t, true, m.Values(h)["restoreLastTenant"])

	m.RestoreLastTenant = boolattr.Value(false)
	data := m.Values(h)
	assert.Contains(t, data, "restoreLastTenant")
	assert.Equal(t, false, data["restoreLastTenant"])

	m = &SessionSettingsModel{}
	assert.NotContains(t, m.Values(h), "restoreLastTenant")

	m = &SessionSettingsModel{}
	m.SetValues(h, map[string]any{"restoreLastTenant": true})
	assert.True(t, m.RestoreLastTenant.ValueBool())

	m = &SessionSettingsModel{RestoreLastTenant: boolattr.Value(true)}
	m.SetValues(h, map[string]any{"restoreLastTenant": false})
	assert.False(t, m.RestoreLastTenant.ValueBool())

	m = &SessionSettingsModel{}
	m.SetValues(h, map[string]any{})
	assert.False(t, m.RestoreLastTenant.IsNull())
	assert.False(t, m.RestoreLastTenant.ValueBool())
	assert.False(t, diags.HasError())
}

func TestSessionSettingsMaxConcurrentSessions(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &SessionSettingsModel{MaxConcurrentSessions: intattr.Value(3)}
	assert.Equal(t, int64(3), m.Values(h)["maxConcurrentSessions"])

	m.MaxConcurrentSessions = intattr.Value(0)
	assert.Equal(t, int64(0), m.Values(h)["maxConcurrentSessions"])

	m = &SessionSettingsModel{}
	assert.NotContains(t, m.Values(h), "maxConcurrentSessions")

	m.SetValues(h, map[string]any{"maxConcurrentSessions": float64(3)})
	assert.Equal(t, int64(3), m.MaxConcurrentSessions.ValueInt64())

	m.SetValues(h, map[string]any{"maxConcurrentSessions": float64(0)})
	assert.Equal(t, int64(0), m.MaxConcurrentSessions.ValueInt64())

	m = &SessionSettingsModel{}
	m.SetValues(h, map[string]any{})
	assert.False(t, m.MaxConcurrentSessions.IsNull())
	assert.Equal(t, int64(0), m.MaxConcurrentSessions.ValueInt64())
	assert.False(t, diags.HasError())
}

func TestSessionSettingsEnableInboundAppInactivity(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &SessionSettingsModel{EnableInboundAppInactivity: boolattr.Value(true)}
	assert.Equal(t, true, m.Values(h)["enableInboundAppInactivity"])

	m.EnableInboundAppInactivity = boolattr.Value(false)
	assert.Equal(t, false, m.Values(h)["enableInboundAppInactivity"])

	m = &SessionSettingsModel{}
	assert.NotContains(t, m.Values(h), "enableInboundAppInactivity")

	m.SetValues(h, map[string]any{"enableInboundAppInactivity": true})
	assert.True(t, m.EnableInboundAppInactivity.ValueBool())

	m.SetValues(h, map[string]any{"enableInboundAppInactivity": false})
	assert.False(t, m.EnableInboundAppInactivity.ValueBool())

	m = &SessionSettingsModel{}
	m.SetValues(h, map[string]any{})
	assert.False(t, m.EnableInboundAppInactivity.IsNull())
	assert.False(t, m.EnableInboundAppInactivity.ValueBool())
	assert.False(t, diags.HasError())
}
