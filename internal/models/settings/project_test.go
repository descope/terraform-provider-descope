package settings_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestProjectSettings(t *testing.T) {
	projectID := testacc.ProjectID(t)
	m := testacc.ProjectSettings(t)
	testacc.Run(t,
		// defaults only
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"id":                 testacc.AttributeIsSet,
				"project_id":         testacc.AttributeIsSet,
				"app_url":            "",
				"custom_domain":      "",
				"apps_custom_domain": "",
				"approved_domains":   []string{},
				"apply_approved_domains_on_flow_execution": false,
				"default_no_sso_apps":                      false,
				"tenant_user_isolation":                    false,
				"allow_auth_hosting_iframe_embedding":      false,
				"disable_auth_hosting":                     false,
				"test_users_loginid_regexp":                "",
				"test_users_static_otp":                    "",
				"test_users_verifier_regexp":               "",
				"trusted_proxy_secret":                     testacc.AttributeIsNotSet,
				"trusted_proxy_any_hostname":               false,
			}),
		},
		// static otp and verifier regexp must be set together
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				test_users_static_otp = "123456"
			`),
			ExpectError: regexp.MustCompile(`set together`),
		},
		// apps custom domain must be a domain name
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				apps_custom_domain = "https://apps.example.com"
			`),
			ExpectError: regexp.MustCompile(`domain name and not a full URL`),
		},
		// apps custom domain must be one of the project's custom domains
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				apps_custom_domain = "apps.example.com"
			`),
			ExpectError: regexp.MustCompile(`configured custom domains`),
		},
		// approved domains can only be applied on flow execution when there are any
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				apply_approved_domains_on_flow_execution = true
			`),
			ExpectError: regexp.MustCompile(`requires the\s+approved_domains attribute`),
		},
		// trusted proxy secret must be long enough
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				trusted_proxy_secret = "too-short"
			`),
			ExpectError: regexp.MustCompile(`visible ASCII characters`),
		},
		// update the settings fields
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				app_url = "https://app.example.com"
				approved_domains = ["example.com", "*.example.dev"]
				apply_approved_domains_on_flow_execution = true
				default_no_sso_apps = true
				allow_auth_hosting_iframe_embedding = true
				disable_auth_hosting = true
				test_users_loginid_regexp = ".*@test\\.example\\.com"
				test_users_static_otp = "123456"
				test_users_verifier_regexp = ".*"
				trusted_proxy_secret = "` + strings.Repeat("testacc-proxy-secret-", 4) + `"
				trusted_proxy_any_hostname = true
			`),
			Check: m.Check(map[string]any{
				"app_url":          "https://app.example.com",
				"approved_domains": []string{"example.com", "*.example.dev"},
				"apply_approved_domains_on_flow_execution": true,
				"default_no_sso_apps":                      true,
				"allow_auth_hosting_iframe_embedding":      true,
				"disable_auth_hosting":                     true,
				"test_users_loginid_regexp":                ".*@test\\.example\\.com",
				"test_users_static_otp":                    "123456",
				"test_users_verifier_regexp":               ".*",
				"trusted_proxy_secret":                     strings.Repeat("testacc-proxy-secret-", 4),
				"trusted_proxy_any_hostname":               true,
			}),
		},
		// import starts from an empty state, so the set values must come back from the backend
		resource.TestStep{
			ResourceName:            m.Path(),
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateIdFunc:       testacc.GenerateImportStateID(m.Path(), "project_id"),
			ImportStateVerifyIgnore: []string{"trusted_proxy_secret"},
		},
		// removing optional fields reverts them to their defaults, and an empty secret clears the stored one
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				trusted_proxy_secret = ""
			`),
			Check: m.Check(map[string]any{
				"app_url":            "",
				"apps_custom_domain": "",
				"approved_domains":   []string{},
				"apply_approved_domains_on_flow_execution": false,
				"default_no_sso_apps":                      false,
				"allow_auth_hosting_iframe_embedding":      false,
				"disable_auth_hosting":                     false,
				"test_users_loginid_regexp":                "",
				"test_users_static_otp":                    "",
				"test_users_verifier_regexp":               "",
				"trusted_proxy_any_hostname":               false,
			}),
		},
		resource.TestStep{
			ResourceName:            m.Path(),
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateIdFunc:       testacc.GenerateImportStateID(m.Path(), "project_id"),
			ImportStateVerifyIgnore: []string{"trusted_proxy_secret"},
		},
	)
}
