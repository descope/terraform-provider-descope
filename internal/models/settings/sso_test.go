package settings_test

import (
	"regexp"
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestSSOSettings(t *testing.T) {
	projectID := testacc.ProjectID(t)
	m := testacc.SSOSettings(t)
	testacc.Run(t,
		// defaults only
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"id":                            testacc.AttributeIsSet,
				"project_id":                    testacc.AttributeIsSet,
				"merge_users":                   false,
				"redirect_url":                  "",
				"allow_duplicate_domains":       false,
				"groups_priority":               false,
				"require_sso_domains":           false,
				"require_groups_attribute_name": false,
				"mandatory_user_attributes.#":   "0",
				"sso_suite_settings.style_id":   "",
				"sso_suite_settings.hide_saml":  false,
			}),
		},
		// update the plain settings fields
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				enable_api_access = true
				merge_users = true
				redirect_url = "https://example.com/sso"
				allow_duplicate_domains = true
				groups_priority = true
				require_sso_domains = true
				require_groups_attribute_name = true
				allow_merge_users_with_multiple_tenants = true
				ignore_invalid_idp_phones = true
				merge_users_keep_login_ids = true
				block_if_email_domain_mismatch = true
				link_users_across_tenants = true
				mandatory_user_attributes = [
					{
						id = "email"
					},
					{
						id = "department"
						custom = true
					}
				]
				sso_suite_settings = {
					hide_scim = true
					hide_role_mapping = true
					hide_fga_mapping = true
					force_domain_verification = true
					show_xaa = true
					hide_audit = true
					support_email = "help@example.com"
					show_help_contact = true
					login_flow_id = "sign-in"
					login_flow_style_id = "login-style"
				}
			`),
			Check: m.Check(map[string]any{
				"enable_api_access":                            true,
				"disabled":                                     false,
				"merge_users":                                  true,
				"redirect_url":                                 "https://example.com/sso",
				"allow_duplicate_domains":                      true,
				"groups_priority":                              true,
				"require_sso_domains":                          true,
				"require_groups_attribute_name":                true,
				"allow_merge_users_with_multiple_tenants":      true,
				"ignore_invalid_idp_phones":                    true,
				"merge_users_keep_login_ids":                   true,
				"block_if_email_domain_mismatch":               true,
				"link_users_across_tenants":                    true,
				"sso_suite_settings.force_domain_verification": true,
				"mandatory_user_attributes.#":                  "2",
				"mandatory_user_attributes.0.id":               "email",
				"mandatory_user_attributes.0.custom":           false,
				"mandatory_user_attributes.1.id":               "department",
				"mandatory_user_attributes.1.custom":           true,
				"sso_suite_settings.hide_scim":                 true,
				"sso_suite_settings.hide_role_mapping":         true,
				"sso_suite_settings.hide_fga_mapping":          true,
				"sso_suite_settings.show_xaa":                  true,
				"sso_suite_settings.hide_audit":                true,
				"sso_suite_settings.support_email":             "help@example.com",
				"sso_suite_settings.show_help_contact":         true,
				"sso_suite_settings.login_flow_id":             "sign-in",
				"sso_suite_settings.login_flow_style_id":       "login-style",
			}),
		},
		// conflicting sso suite settings are rejected
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				sso_suite_settings = {
					hide_saml = true
					hide_oidc = true
				}
			`),
			ExpectError: regexp.MustCompile(`hide_oidc and hide_saml cannot both be true`),
		},
		// the suite must offer either SSO or SCIM configuration
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				sso_suite_settings = {
					hide_sso = true
					hide_scim = true
				}
			`),
			ExpectError: regexp.MustCompile(`hide_sso and hide_scim cannot both be true`),
		},
		// the deprecated combined flag conflicts with the split pair even when values are false
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				sso_suite_settings = {
					hide_groups_mapping = true
					hide_role_mapping = false
				}
			`),
			ExpectError: regexp.MustCompile(`hide_groups_mapping attribute cannot be combined`),
		},
		// removing optional fields reverts them to their defaults
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"enable_api_access":                       true,
				"merge_users":                             false,
				"redirect_url":                            "",
				"allow_duplicate_domains":                 false,
				"groups_priority":                         false,
				"require_sso_domains":                     false,
				"require_groups_attribute_name":           false,
				"allow_merge_users_with_multiple_tenants": false,
				"ignore_invalid_idp_phones":               false,
				"merge_users_keep_login_ids":              false,
				"block_if_email_domain_mismatch":          false,
				"link_users_across_tenants":               false,
				"mandatory_user_attributes.#":             "0",
				"sso_suite_settings.hide_scim":            false,
				"sso_suite_settings.hide_role_mapping":    false,
				"sso_suite_settings.hide_fga_mapping":     false,
				"sso_suite_settings.show_xaa":             false,
				"sso_suite_settings.hide_audit":           false,
				"sso_suite_settings.support_email":        "",
				"sso_suite_settings.show_help_contact":    false,
				"sso_suite_settings.login_flow_id":        "",
				"sso_suite_settings.login_flow_style_id":  "",
				"email_connector_id":                      "",
				"external_email_template_id":              "",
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

func TestSSOSettingsTemplates(t *testing.T) {
	projectID := testacc.ProjectID(t)
	c := testacc.NewResource(t, "generic_email_gateway_connector")
	name := testacc.GenerateAlias(t)
	e := testacc.EmailTemplate(t)
	m := testacc.SSOSettings(t)
	testacc.Run(t,
		// a custom email connector with an active template selected by reference
		resource.TestStep{
			Config: c.Config(`
				project_id = "`+projectID+`"
				post_url = "https://mail.example.com/send"
			`) + e.Block(`
				project_id = "`+projectID+`"
				method = "sso"
				name = "`+name+`"
				subject = "SSO invitation"
				html_body = "Follow the link in this email to connect"
			`) + m.Block(`
				project_id = "`+projectID+`"
				email_connector_id = `+c.Path()+`.id
				email_template_id = `+e.Path()+`.id
				external_email_template_id = "d-external"
			`),
			Check: m.Check(map[string]any{
				"email_connector_id":         testacc.AttributeIsSet,
				"email_template_id":          testacc.AttributeIsSet,
				"external_email_template_id": "d-external",
			}),
		},
		// Dropping the reference resets the selection to the built-in System template; the settings update runs first, so the same apply can destroy it.
		resource.TestStep{
			Config: c.Config(`
				project_id = "`+projectID+`"
				post_url = "https://mail.example.com/send"
			`) + m.Block(`
				project_id = "`+projectID+`"
			`),
			Check: m.Check(map[string]any{"email_template_id": ""}),
		},
	)
}
