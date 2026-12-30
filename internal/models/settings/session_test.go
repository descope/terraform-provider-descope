package settings_test

import (
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestSessionSettings(t *testing.T) {
	projectID := testacc.ProjectID(t)
	m := testacc.SessionSettings(t)
	testacc.Run(t,
		// session limit and inbound app inactivity set on create
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				max_concurrent_sessions = 5
				enable_inbound_app_inactivity = false
			`),
			Check: m.Check(map[string]any{
				"max_concurrent_sessions":       5,
				"enable_inbound_app_inactivity": false,
			}),
		},
		// defaults only, and the inbound app inactivity set before is kept
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"id":                                     testacc.AttributeIsSet,
				"project_id":                             testacc.AttributeIsSet,
				"refresh_token_expiration":               "4 weeks",
				"refresh_token_rotation":                 false,
				"refresh_token_response_method":          "response_body",
				"refresh_token_cookie_policy":            "none",
				"session_token_expiration":               "10 minutes",
				"step_up_token_expiration":               "10 minutes",
				"access_key_session_token_expiration":    "10 minutes",
				"trusted_device_extend_on_trusted_login": false,
				"enable_inactivity":                      false,
				"inactivity_time":                        "12 minutes",
				"restore_last_tenant":                    false,
				"max_concurrent_sessions":                0,
				"enable_inbound_app_inactivity":          false,
			}),
		},
		// update the settings fields
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				refresh_token_expiration = "2 weeks"
				refresh_token_rotation = true
				refresh_token_response_method = "cookies"
				refresh_token_cookie_policy = "strict"
				session_token_expiration = "15 minutes"
				step_up_token_expiration = "8 minutes"
				trusted_device_token_expiration = "52 weeks"
				trusted_device_extend_on_trusted_login = true
				session_token_response_method = "cookies"
				session_token_cookie_policy = "lax"
				enable_inactivity = true
				inactivity_time = "30 minutes"
				restore_last_tenant = true
				max_concurrent_sessions = 3
				enable_inbound_app_inactivity = true
			`),
			Check: m.Check(map[string]any{
				"refresh_token_expiration":               "2 weeks",
				"refresh_token_rotation":                 true,
				"refresh_token_response_method":          "cookies",
				"refresh_token_cookie_policy":            "strict",
				"session_token_expiration":               "15 minutes",
				"step_up_token_expiration":               "8 minutes",
				"trusted_device_token_expiration":        "52 weeks",
				"trusted_device_extend_on_trusted_login": true,
				"session_token_response_method":          "cookies",
				"session_token_cookie_policy":            "lax",
				"enable_inactivity":                      true,
				"inactivity_time":                        "30 minutes",
				"restore_last_tenant":                    true,
				"max_concurrent_sessions":                3,
				"enable_inbound_app_inactivity":          true,
			}),
		},
		// import while the settings differ from their defaults
		resource.TestStep{
			ResourceName:      m.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(m.Path(), "project_id"),
		},
		// removing optional fields reverts them to their defaults, except inbound app inactivity which keeps its value
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"refresh_token_expiration":               "4 weeks",
				"refresh_token_rotation":                 false,
				"refresh_token_response_method":          "response_body",
				"refresh_token_cookie_policy":            "none",
				"session_token_expiration":               "10 minutes",
				"session_token_response_method":          "response_body",
				"session_token_cookie_policy":            "none",
				"step_up_token_expiration":               "10 minutes",
				"trusted_device_token_expiration":        "365 days",
				"trusted_device_extend_on_trusted_login": false,
				"enable_inactivity":                      false,
				"inactivity_time":                        "12 minutes",
				"restore_last_tenant":                    false,
				"max_concurrent_sessions":                0,
				"enable_inbound_app_inactivity":          true,
			}),
		},
		resource.TestStep{
			ResourceName:      m.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(m.Path(), "project_id"),
		},
	)
}
