package dynamicregistrationtemplate_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/dynamicregistrationtemplate"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDynamicRegistrationTemplate(t *testing.T) {
	projectID := testacc.ProjectID(t)
	d := testacc.DynamicRegistrationTemplate(t)
	project := `project_id = "` + projectID + `"`

	var templateID, createdTime string
	captureID := func(s string) error {
		templateID = s
		return nil
	}
	sameID := func(s string) error {
		if s != templateID {
			return fmt.Errorf("expected id to be preserved as %s, got %s", templateID, s)
		}
		return nil
	}
	captureCreatedTime := func(s string) error {
		createdTime = s
		return testacc.AttributeMatchesPattern(`^[1-9][0-9]*$`)(s)
	}
	sameCreatedTime := func(s string) error {
		if s != createdTime {
			return fmt.Errorf("expected created_time to be preserved as %s, got %s", createdTime, s)
		}
		return nil
	}

	// creates a template with every attribute set
	createStep := resource.TestStep{
		Config: d.Config(project,
			`description = "a template"`,
			`login_page_url = "https://example.com/login"`,
			`skip_consent_screen = true`,
			`force_add_all_authorization_info = true`,
			`tags = ["alpha", "beta"]`,
			`session_settings = {
				enabled = true
				refresh_token_expiration = "4 weeks"
				session_token_expiration = "15 minutes"
				key_session_token_expiration = "20 minutes"
				enable_inactivity = true
				inactivity_time = "1 hour"
			}`,
		),
		Check: d.Check(map[string]any{
			"id":                               captureID,
			"project_id":                       projectID,
			"name":                             d.Name,
			"description":                      "a template",
			"login_page_url":                   "https://example.com/login",
			"skip_consent_screen":              true,
			"force_add_all_authorization_info": true,
			"tags":                             []string{"alpha", "beta"},
			"fallback_client_logo":             "",
			"created_time":                     captureCreatedTime,
			"session_settings.enabled":         true,
			"session_settings.refresh_token_expiration":     "4 weeks",
			"session_settings.session_token_expiration":     "15 minutes",
			"session_settings.key_session_token_expiration": "20 minutes",
			"session_settings.user_template_id":             "",
			"session_settings.key_template_id":              "",
			"session_settings.enable_inactivity":            true,
			"session_settings.inactivity_time":              "1 hour",
		}),
	}

	// updates some attributes in place
	updateStep := resource.TestStep{
		Config: d.Config(project,
			`description = "updated"`,
			`login_page_url = "https://example.com/other"`,
			`skip_consent_screen = false`,
			`tags = ["gamma"]`,
			`session_settings = {
				enabled = true
				session_token_expiration = "30 minutes"
			}`,
		),
		Check: d.Check(map[string]any{
			"id":                               sameID,
			"created_time":                     sameCreatedTime,
			"description":                      "updated",
			"login_page_url":                   "https://example.com/other",
			"skip_consent_screen":              false,
			"force_add_all_authorization_info": false,
			"tags":                             []string{"gamma"},
			"session_settings.enabled":         true,
			"session_settings.refresh_token_expiration": "0 seconds",
			"session_settings.session_token_expiration": "30 minutes",
			"session_settings.enable_inactivity":        false,
			"session_settings.inactivity_time":          "0 seconds",
		}),
	}

	importStep := resource.TestStep{
		ResourceName:      d.Path(),
		ImportState:       true,
		ImportStateVerify: true,
		ImportStateIdFunc: testacc.GenerateImportStateID(d.Path(), "project_id", "id"),
	}

	// returns to the minimal configuration, which resets every attribute to its default
	minimalStep := resource.TestStep{
		Config: d.Config(project),
		Check: d.Check(map[string]any{
			"id":                               sameID,
			"created_time":                     sameCreatedTime,
			"description":                      "",
			"login_page_url":                   "",
			"skip_consent_screen":              false,
			"force_add_all_authorization_info": false,
			"tags":                             []string{},
			"fallback_client_logo":             "",
			"session_settings.enabled":         false,
			"session_settings.session_token_expiration": "0 seconds",
		}),
	}

	testacc.RunWithDestroyCheck(t, "descope_dynamic_registration_template", createStep, updateStep, importStep, minimalStep)
}

func TestDynamicRegistrationTemplateInvalid(t *testing.T) {
	projectID := testacc.ProjectID(t)
	d := testacc.DynamicRegistrationTemplate(t)
	project := `project_id = "` + projectID + `"`

	testacc.Run(t,
		resource.TestStep{
			Config:      d.Config(project, `login_page_url = "not a url"`),
			ExpectError: regexp.MustCompile(`must be a valid URL`),
		},
		resource.TestStep{
			Config:      d.Config(project, `session_settings = { enabled = true, session_token_expiration = "1 minute" }`),
			ExpectError: regexp.MustCompile(`session_token_expiration`),
		},
	)
}

func TestSessionSettingsValidate(t *testing.T) {
	str := types.StringValue
	cases := []struct {
		name  string
		model dynamicregistrationtemplate.SessionSettingsModel
		valid bool
	}{
		{"inherited", dynamicregistrationtemplate.SessionSettingsModel{Enabled: types.BoolValue(false), SessionTokenExpiration: str("1 minute"), EnableInactivity: types.BoolValue(true), InactivityTime: str("0 seconds")}, true},
		{"custom without session duration", dynamicregistrationtemplate.SessionSettingsModel{Enabled: types.BoolValue(true), SessionTokenExpiration: str("0 seconds")}, true},
		{"custom session duration in range", dynamicregistrationtemplate.SessionSettingsModel{Enabled: types.BoolValue(true), SessionTokenExpiration: str("3 minutes")}, true},
		{"custom session duration too short", dynamicregistrationtemplate.SessionSettingsModel{Enabled: types.BoolValue(true), SessionTokenExpiration: str("2 minutes")}, false},
		{"custom session duration too long", dynamicregistrationtemplate.SessionSettingsModel{Enabled: types.BoolValue(true), SessionTokenExpiration: str("31 days")}, false},
		{"custom inactivity with time", dynamicregistrationtemplate.SessionSettingsModel{Enabled: types.BoolValue(true), EnableInactivity: types.BoolValue(true), InactivityTime: str("1 hour")}, true},
		{"custom inactivity without time", dynamicregistrationtemplate.SessionSettingsModel{Enabled: types.BoolValue(true), EnableInactivity: types.BoolValue(true), InactivityTime: str("0 seconds")}, false},
		{"unknown values skip validation", dynamicregistrationtemplate.SessionSettingsModel{Enabled: types.BoolUnknown(), SessionTokenExpiration: str("1 minute")}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			diags := diag.Diagnostics{}
			c.model.Validate(helpers.NewHandler(context.Background(), &diags))
			assert.Equal(t, c.valid, !diags.HasError(), "%v", diags)
		})
	}
}

func TestDynamicRegistrationTemplateSetValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := &dynamicregistrationtemplate.DynamicRegistrationTemplateModel{}
	m.SetValues(h, map[string]any{
		"id":          "DRT123",
		"version":     "3",
		"name":        "template",
		"createdTime": "1767225600000",
		"tags":        []any{"alpha"},
		"sessionSettings": map[string]any{
			"enabled":                    true,
			"sessionTokenExpiration":     float64(15),
			"sessionTokenExpirationUnit": "minutes",
		},
	})
	assert.Equal(t, "DRT123", m.ID.ValueString())
	assert.Equal(t, int64(1767225600000), m.CreatedTime.ValueInt64())
	assert.Equal(t, "", m.Description.ValueString())
	assert.False(t, m.Description.IsNull())
	assert.False(t, m.SkipConsentScreen.IsNull())
	assert.False(t, m.SkipConsentScreen.ValueBool())

	settings, diags := m.SessionSettings.ToObject(context.Background())
	require.False(t, diags.HasError(), "%v", diags)
	assert.True(t, settings.Enabled.ValueBool())
	assert.Equal(t, "15 minutes", settings.SessionTokenExpiration.ValueString())
	assert.Equal(t, "0 seconds", settings.RefreshTokenExpiration.ValueString())
	assert.Equal(t, "0 seconds", settings.InactivityTime.ValueString())
	assert.False(t, settings.EnableInactivity.ValueBool())
	assert.Equal(t, "", settings.UserTemplateID.ValueString())

	data := m.Values(h)
	assert.NotContains(t, data, "createdTime")
	assert.NotContains(t, data, "id")
	assert.NotContains(t, data, "version")
}
