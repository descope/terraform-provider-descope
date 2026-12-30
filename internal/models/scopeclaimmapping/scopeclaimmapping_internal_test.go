package scopeclaimmapping

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/setattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strmapattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScopeClaimMappingRoundTrip(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	data := map[string]any{"mappings": []any{
		map[string]any{
			"scope":       "profile",
			"claims":      map[string]any{"email": "{{user.email}}", "plan": "free"},
			"description": "Profile claims",
			"claimTargets": map[string]any{
				"email": map[string]any{"tokens": []any{"userInfo", "idToken"}},
				"plan":  map[string]any{"tokens": []any{"accessToken"}},
			},
			"addToNewApplications": true,
		},
		map[string]any{"scope": "billing", "claimTargets": nil},
	}}

	m := &ProjectScopeClaimMappingModel{}
	m.SetValues(h, data)
	require.False(t, diags.HasError())
	assert.Equal(t, map[string]any{"mappings": []any{
		map[string]any{
			"scope":       "profile",
			"claims":      map[string]string{"email": "{{user.email}}", "plan": "free"},
			"description": "Profile claims",
			"claimTargets": map[string]any{
				"email": map[string]any{"tokens": []string{"idToken", "userInfo"}},
				"plan":  map[string]any{"tokens": []string{"accessToken"}},
			},
			"addToNewApplications": true,
		},
		map[string]any{
			"scope":                "billing",
			"claims":               map[string]string{},
			"description":          "",
			"claimTargets":         map[string]any{},
			"addToNewApplications": false,
		},
	}}, m.Values(h))
	require.False(t, diags.HasError())
}

func TestScopeClaimMappingKeepsEmptyTokens(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &ProjectScopeClaimMappingModel{Mappings: listattr.Value([]*ProjectScopeClaimEntryModel{{
		Scope:  stringattr.Value("profile"),
		Claims: strmapattr.Value(map[string]string{"email": "{{user.email}}", "plan": "free", "team": "core"}),
		ClaimTargets: setattr.Value([]*ProjectScopeClaimTargetModel{
			{Claim: stringattr.Value("email"), Tokens: strsetattr.Empty()},
			{Claim: stringattr.Value("plan"), Tokens: strsetattr.Empty()},
			{Claim: stringattr.Value("team"), Tokens: strsetattr.Value([]string{"idToken"})},
			{Claim: stringattr.Value("removed"), Tokens: strsetattr.Empty()},
		}),
	}})}

	m.SetValues(h, map[string]any{"mappings": []any{map[string]any{
		"scope":        "profile",
		"claims":       map[string]any{"email": "{{user.email}}", "plan": "free", "team": "core"},
		"claimTargets": map[string]any{"plan": map[string]any{"tokens": []any{"accessToken"}}},
	}}})
	require.False(t, diags.HasError())

	mappings, _ := m.Values(h)["mappings"].([]any)
	require.Len(t, mappings, 1)
	entry, _ := mappings[0].(map[string]any)
	assert.Equal(t, map[string]any{
		"email": map[string]any{"tokens": []string{}},
		"plan":  map[string]any{"tokens": []string{"accessToken"}},
	}, entry["claimTargets"])
	require.False(t, diags.HasError())
}

func TestScopeClaimMappingEmpty(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &ProjectScopeClaimMappingModel{}
	m.SetValues(h, map[string]any{})
	assert.Equal(t, 0, len(m.Mappings.Elements()))
	assert.False(t, m.Mappings.IsNull())

	m.Mappings = listattr.Empty[ProjectScopeClaimEntryModel]()
	assert.Equal(t, map[string]any{"mappings": []any{}}, m.Values(h))
	require.False(t, diags.HasError())
}
