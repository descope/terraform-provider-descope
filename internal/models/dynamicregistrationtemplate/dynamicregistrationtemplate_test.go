package dynamicregistrationtemplate_test

import (
	"fmt"
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDynamicRegistrationTemplate(t *testing.T) {
	projectID := testacc.ProjectID(t)
	d := testacc.DynamicRegistrationTemplate(t)
	project := `project_id = "` + projectID + `"`

	var templateID, createdTime string
	captureID := func(s string) error {
		if s == "" {
			return fmt.Errorf("expected id to be set")
		}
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
		if err := testacc.AttributeMatchesPattern(`^[1-9][0-9]*$`)(s); err != nil {
			return err
		}
		createdTime = s
		return nil
	}
	sameCreatedTime := func(s string) error {
		if s != createdTime {
			return fmt.Errorf("expected created_time to be preserved as %s, got %s", createdTime, s)
		}
		return nil
	}

	// Creates a template with only a name and checks the defaults
	createStep := resource.TestStep{
		Config: d.Config(project),
		Check: d.Check(map[string]any{
			"id":                               captureID,
			"project_id":                       projectID,
			"name":                             d.Name,
			"description":                      "",
			"login_page_url":                   "",
			"skip_consent_screen":              false,
			"force_add_all_authorization_info": false,
			"tags":                             []string{},
			"fallback_client_logo":             "",
			"created_time":                     captureCreatedTime,
		}),
	}

	d.Name += "-renamed"
	// Sets every attribute, including the session settings
	updateStep := resource.TestStep{
		Config: d.Config(project, `description = "updated"`, `login_page_url = "https://example.com/login"`, `skip_consent_screen = true`,
			`force_add_all_authorization_info = true`, `tags = ["mcp", "dcr"]`, `fallback_client_logo = "https://example.com/logo.png"`,
			`session_settings = {
				enabled = true
				refresh_token_expiration = "4 weeks"
				session_token_expiration = "15 minutes"
				key_session_token_expiration = "30 minutes"
				enable_inactivity = true
				inactivity_time = "1 hours"
			}`),
		Check: d.Check(map[string]any{
			"id":                               sameID,
			"name":                             d.Name,
			"description":                      "updated",
			"login_page_url":                   "https://example.com/login",
			"skip_consent_screen":              true,
			"force_add_all_authorization_info": true,
			"tags":                             []string{"mcp", "dcr"},
			"fallback_client_logo":             "https://example.com/logo.png",
			"created_time":                     sameCreatedTime,
			"session_settings.enabled":         true,
			"session_settings.refresh_token_expiration":     "4 weeks",
			"session_settings.session_token_expiration":     "15 minutes",
			"session_settings.key_session_token_expiration": "30 minutes",
			"session_settings.user_template_id":             "",
			"session_settings.key_template_id":              "",
			"session_settings.enable_inactivity":            true,
			"session_settings.inactivity_time":              "1 hours",
		}),
	}

	importStep := resource.TestStep{
		ResourceName:      d.Path(),
		ImportState:       true,
		ImportStateVerify: true,
		ImportStateIdFunc: testacc.GenerateImportStateID(d.Path(), "project_id", "id"),
	}

	// Goes back to the minimal configuration, resetting the attributes with defaults while the session settings keep their values
	minimalStep := resource.TestStep{
		Config: d.Config(project),
		Check: d.Check(map[string]any{
			"id":                               sameID,
			"description":                      "",
			"login_page_url":                   "",
			"skip_consent_screen":              false,
			"force_add_all_authorization_info": false,
			"tags":                             []string{},
			"fallback_client_logo":             "",
			"created_time":                     sameCreatedTime,
			"session_settings.enabled":         true,
			"session_settings.refresh_token_expiration": "4 weeks",
			"session_settings.session_token_expiration": "15 minutes",
			"session_settings.enable_inactivity":        true,
			"session_settings.inactivity_time":          "1 hours",
		}),
	}

	testacc.RunWithDestroyCheck(t, "descope_dynamic_registration_template", createStep, updateStep, importStep, minimalStep)
}
