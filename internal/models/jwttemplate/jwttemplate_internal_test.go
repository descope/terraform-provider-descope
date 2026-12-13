package jwttemplate

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/jsonattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTTemplateSetValuesMissingKeys(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &JWTTemplateModel{}
	m.SetValues(h, map[string]any{"id": "JT1", "name": "n", "type": "user"})
	require.False(t, diags.HasError(), "%v", diags.Errors())

	assert.False(t, m.Source.IsNull())
	assert.False(t, m.Source.IsUnknown())
	assert.Equal(t, "", m.Source.ValueString())
	assert.False(t, m.Tags.IsNull())
	assert.Empty(t, m.Tags.Elements())
	assert.False(t, m.OmitCustomClaimsFromDSR.IsNull())
	assert.False(t, m.OmitCustomClaimsFromDSR.ValueBool())
}

func TestJWTTemplateSetValues(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &JWTTemplateModel{}
	m.SetValues(h, map[string]any{"id": "JT1", "source": "lib-1", "tags": []any{"b", "a"}, "omitCustomClaimsFromDSR": true})
	require.False(t, diags.HasError(), "%v", diags.Errors())

	assert.Equal(t, "lib-1", m.Source.ValueString())
	assert.True(t, m.Tags.Equal(strsetattr.Value([]string{"a", "b"})))
	assert.True(t, m.OmitCustomClaimsFromDSR.ValueBool())
}

func TestJWTTemplateValues(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &JWTTemplateModel{Template: jsonattr.Value(`{}`), Source: stringattr.Value("lib-1"), Tags: strsetattr.Value([]string{"b", "a"}), OmitCustomClaimsFromDSR: boolattr.Value(true)}
	data := m.Values(h)
	require.False(t, diags.HasError(), "%v", diags.Errors())
	assert.NotContains(t, data, "source")
	assert.Equal(t, []string{"a", "b"}, data["tags"])
	assert.Equal(t, true, data["omitCustomClaimsFromDSR"])

	m = &JWTTemplateModel{Template: jsonattr.Value(`{}`), Source: stringattr.Value(""), Tags: strsetattr.Value([]string{}), OmitCustomClaimsFromDSR: boolattr.Value(false)}
	data = m.Values(h)
	require.False(t, diags.HasError(), "%v", diags.Errors())
	assert.NotContains(t, data, "source")
	assert.Contains(t, data, "tags")
	assert.Empty(t, data["tags"])
	assert.Equal(t, false, data["omitCustomClaimsFromDSR"])
}
