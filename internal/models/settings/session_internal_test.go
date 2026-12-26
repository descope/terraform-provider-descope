package settings

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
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
