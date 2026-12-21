package settings

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/types/valuesettype"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectSettingsAppsCustomDomain(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &ProjectSettingsModel{AppsCustomDomain: stringattr.Value("apps.acme.com"), ApprovedDomains: strsetattr.Value([]string{})}
	assert.Equal(t, "apps.acme.com", m.Values(h)["appsCustomDomain"])

	m.AppsCustomDomain = stringattr.Value("")
	data := m.Values(h)
	assert.Contains(t, data, "appsCustomDomain")
	assert.Equal(t, "", data["appsCustomDomain"])

	m = &ProjectSettingsModel{}
	m.SetValues(h, map[string]any{"appsCustomDomain": "apps.acme.com"})
	assert.Equal(t, "apps.acme.com", m.AppsCustomDomain.ValueString())

	m = &ProjectSettingsModel{}
	m.SetValues(h, map[string]any{})
	assert.False(t, m.AppsCustomDomain.IsNull())
	assert.Equal(t, "", m.AppsCustomDomain.ValueString())
	assert.False(t, diags.HasError())

	m = &ProjectSettingsModel{AppsCustomDomain: stringattr.Value("https://apps.acme.com")}
	m.Validate(h)
	assert.True(t, diags.HasError())
}

func TestProjectSettingsApplyApprovedDomainsOnFlowExecution(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)

	m := &ProjectSettingsModel{ApplyApprovedDomainsOnFlowExecution: boolattr.Value(true), ApprovedDomains: strsetattr.Value([]string{})}
	assert.Equal(t, true, m.Values(h)["applyTrustedDomainsOnFlows"])

	m.ApplyApprovedDomainsOnFlowExecution = boolattr.Value(false)
	data := m.Values(h)
	assert.Contains(t, data, "applyTrustedDomainsOnFlows")
	assert.Equal(t, false, data["applyTrustedDomainsOnFlows"])

	m = &ProjectSettingsModel{}
	m.SetValues(h, map[string]any{"applyTrustedDomainsOnFlows": true})
	assert.True(t, m.ApplyApprovedDomainsOnFlowExecution.ValueBool())

	m = &ProjectSettingsModel{}
	m.SetValues(h, map[string]any{})
	assert.False(t, m.ApplyApprovedDomainsOnFlowExecution.IsNull())
	assert.False(t, m.ApplyApprovedDomainsOnFlowExecution.ValueBool())
	assert.False(t, diags.HasError())
}

func TestProjectSettingsApplyApprovedDomainsOnFlowExecutionRequiresDomains(t *testing.T) {
	validate := func(m *ProjectSettingsModel) diag.Diagnostics {
		var diags diag.Diagnostics
		m.Validate(helpers.NewHandler(context.Background(), &diags))
		return diags
	}

	diags := validate(&ProjectSettingsModel{ApplyApprovedDomainsOnFlowExecution: boolattr.Value(true), ApprovedDomains: strsetattr.Value([]string{})})
	require.Len(t, diags.Errors(), 1)
	assert.Contains(t, diags.Errors()[0].Detail(), "requires the approved_domains attribute")

	diags = validate(&ProjectSettingsModel{ApplyApprovedDomainsOnFlowExecution: boolattr.Value(true)})
	require.Len(t, diags.Errors(), 1)
	assert.Contains(t, diags.Errors()[0].Detail(), "requires the approved_domains attribute")

	diags = validate(&ProjectSettingsModel{ApplyApprovedDomainsOnFlowExecution: boolattr.Value(true), ApprovedDomains: strsetattr.Value([]string{"example.com"})})
	assert.False(t, diags.HasError())

	diags = validate(&ProjectSettingsModel{ApplyApprovedDomainsOnFlowExecution: boolattr.Value(false), ApprovedDomains: strsetattr.Value([]string{})})
	assert.False(t, diags.HasError())

	diags = validate(&ProjectSettingsModel{ApplyApprovedDomainsOnFlowExecution: boolattr.Value(true), ApprovedDomains: valuesettype.NewUnknownValue[types.String](context.Background())})
	assert.False(t, diags.HasError())

	diags = validate(&ProjectSettingsModel{ApplyApprovedDomainsOnFlowExecution: types.BoolUnknown(), ApprovedDomains: strsetattr.Value([]string{})})
	assert.False(t, diags.HasError())
}
