package resource_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	res "github.com/descope/terraform-provider-descope/internal/models/resource"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

func TestMCPResourceValidation(t *testing.T) {
	dcr := objattr.Value(&res.ResourceDynamicRegistrationModel{FlowID: types.StringValue(""), DisableApprovedScopesAsDefault: types.BoolValue(false)})
	cimd := objattr.Value(&res.ResourceCIMDModel{DomainPolicies: listattr.Value([]*res.ResourceCIMDDomainPolicyModel{{DomainPattern: types.StringValue("*"), Enabled: types.BoolValue(true)}})})
	base := func() *res.MCPResourceModel {
		return &res.MCPResourceModel{
			URIs:         strlistattr.Value([]string{"https://mcp.example.com"}),
			IssuerType:   types.StringValue("mcpServer"),
			UseTemplate:  types.BoolValue(false),
			TemplateID:   types.StringValue(""),
			LoginPageURL: types.StringValue(""),
			Tags:         strsetattr.Value([]string{}),
		}
	}
	testCases := []struct {
		name    string
		modify  func(m *res.MCPResourceModel)
		message string
	}{
		{"no client registration", func(_ *res.MCPResourceModel) {}, ""},
		{"ordinary tags", func(m *res.MCPResourceModel) { m.Tags = strsetattr.Value([]string{"internal", "gateways"}) }, ""},
		{"gateway tag", func(m *res.MCPResourceModel) { m.Tags = strsetattr.Value([]string{"internal", "gateway"}) }, "reserved"},
		{"template without an id", func(m *res.MCPResourceModel) { m.UseTemplate = types.BoolValue(true) }, "template_id"},
		{"template with an id", func(m *res.MCPResourceModel) {
			m.UseTemplate = types.BoolValue(true)
			m.TemplateID = types.StringValue("DT123")
		}, ""},
		{"dynamic registration without a login page", func(m *res.MCPResourceModel) { m.DynamicRegistration = dcr }, "login_page_url"},
		{"cimd without a login page", func(m *res.MCPResourceModel) { m.CIMD = cimd }, "login_page_url"},
		{"dynamic registration with a login page", func(m *res.MCPResourceModel) {
			m.DynamicRegistration = dcr
			m.LoginPageURL = types.StringValue("https://login.example.com")
		}, ""},
		{"dynamic registration with a template", func(m *res.MCPResourceModel) {
			m.DynamicRegistration = dcr
			m.UseTemplate = types.BoolValue(true)
			m.TemplateID = types.StringValue("DT123")
		}, ""},
		{"dynamic registration with the project issuer", func(m *res.MCPResourceModel) {
			m.DynamicRegistration = dcr
			m.IssuerType = types.StringValue("project")
			m.LoginPageURL = types.StringValue("https://login.example.com")
		}, "issuer_type"},
		{"cimd with the project issuer and no override", func(m *res.MCPResourceModel) {
			m.CIMD = cimd
			m.IssuerType = types.StringValue("project")
		}, "override_project_settings"},
		{"cimd with the project issuer, an override and no login page", func(m *res.MCPResourceModel) {
			m.CIMD = cimd
			m.IssuerType = types.StringValue("project")
			m.OverrideProjectSettings = types.BoolValue(true)
		}, ""},
		{"unknown issuer type is not validated", func(m *res.MCPResourceModel) {
			m.DynamicRegistration = dcr
			m.IssuerType = types.StringUnknown()
		}, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := base()
			tc.modify(m)
			diags := validate(t, m)
			if tc.message == "" {
				require.False(t, diags.HasError(), "unexpected error: %v", diags)
			} else {
				requireInvalid(t, diags, tc.message)
			}
		})
	}
}

func TestMCPResource(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.MCPResource(t)
	uri := "https://" + strings.ToLower(r.Name) + ".example.com/mcp"
	testacc.RunWithDestroyCheck(t, "descope_mcp_resource",
		// create with only the required fields, so the defaults are pinned
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["` + uri + `"]
			`),
			Check: r.Check(map[string]any{
				"id":                                testacc.AttributeIsSet,
				"project_id":                        projectID,
				"name":                              r.Name,
				"description":                       "",
				"uris.#":                            "1",
				"uris.0":                            uri,
				"permissions_scopes.#":              "0",
				"connections_scopes.#":              "0",
				"translation.connector_id":          testacc.AttributeIsNotSet,
				"rar_schemas.#":                     "0",
				"issuer_type":                       "mcpServer",
				"override_project_settings":         false,
				"dynamic_registration.flow_id":      testacc.AttributeIsNotSet,
				"cimd.domain_policies.#":            testacc.AttributeIsNotSet,
				"use_template":                      false,
				"template_id":                       "",
				"login_page_url":                    "",
				"skip_consent_screen":               false,
				"force_add_all_authorization_info":  false,
				"tags.#":                            "0",
				"fallback_client_logo":              "",
				"session_settings.user_template_id": testacc.AttributeIsNotSet,
			}),
		},
		// populate every attribute and nested block
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				description = "orders mcp server"
				uris = ["` + uri + `"]
				permissions_scopes = [
					{ name = "orders:read", description = "Read orders" },
				]
				dynamic_registration = {
					disable_approved_scopes_as_default = true
				}
				cimd = {
					domain_policies = [
						{ domain_pattern = "blocked.example.com", enabled = false },
						{ domain_pattern = "*.example.com", enabled = true },
					]
				}
				login_page_url = "https://login.example.com/consent"
				skip_consent_screen = true
				force_add_all_authorization_info = true
				tags = ["orders", "internal"]
				session_settings = {
					refresh_token_expiration = "8 weeks"
					session_token_expiration = "20 minutes"
					key_session_token_expiration = "15 minutes"
					enable_inactivity = true
					inactivity_time = "30 minutes"
				}
			`),
			Check: r.Check(map[string]any{
				"description":                  "orders mcp server",
				"permissions_scopes.#":         "1",
				"issuer_type":                  "mcpServer",
				"dynamic_registration.flow_id": "",
				"dynamic_registration.disable_approved_scopes_as_default": true,
				"cimd.domain_policies.#":                                  "2",
				"cimd.domain_policies.0.domain_pattern":                   "blocked.example.com",
				"cimd.domain_policies.0.enabled":                          false,
				"cimd.domain_policies.1.domain_pattern":                   "*.example.com",
				"cimd.domain_policies.1.enabled":                          true,
				"login_page_url":                                          "https://login.example.com/consent",
				"skip_consent_screen":                                     true,
				"force_add_all_authorization_info":                        true,
				"tags":                                                    []string{"orders", "internal"},
				"session_settings.refresh_token_expiration":               "8 weeks",
				"session_settings.session_token_expiration":               "20 minutes",
				"session_settings.key_session_token_expiration":           "15 minutes",
				"session_settings.user_template_id":                       "",
				"session_settings.key_template_id":                        "",
				"session_settings.enable_inactivity":                      true,
				"session_settings.inactivity_time":                        "30 minutes",
			}),
		},
		// blocks with only their defaults are still enabled
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["` + uri + `"]
				dynamic_registration = {}
				login_page_url = "https://login.example.com/consent"
				session_settings = {}
			`),
			Check: r.Check(map[string]any{
				"description": "",
				"dynamic_registration.disable_approved_scopes_as_default": false,
				"cimd.domain_policies.#":                                  testacc.AttributeIsNotSet,
				"skip_consent_screen":                                     false,
				"tags.#":                                                  "0",
				"session_settings.refresh_token_expiration":               "4 weeks",
				"session_settings.session_token_expiration":               "10 minutes",
				"session_settings.key_session_token_expiration":           "10 minutes",
				"session_settings.enable_inactivity":                      false,
				"session_settings.inactivity_time":                        "12 minutes",
			}),
		},
		resource.TestStep{
			ResourceName:            r.Path(),
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateIdFunc:       testacc.GenerateImportStateID(r.Path(), "project_id", "id"),
			ImportStateVerifyIgnore: []string{"deletion_protection"},
		},
		// removing the blocks turns them off
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["` + uri + `"]
			`),
			Check: r.Check(map[string]any{
				"dynamic_registration.flow_id":      testacc.AttributeIsNotSet,
				"cimd.domain_policies.#":            testacc.AttributeIsNotSet,
				"login_page_url":                    "",
				"session_settings.user_template_id": testacc.AttributeIsNotSet,
			}),
		},
		resource.TestStep{
			ResourceName:            r.Path(),
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateIdFunc:       testacc.GenerateImportStateID(r.Path(), "project_id", "id"),
			ImportStateVerifyIgnore: []string{"deletion_protection"},
		},
	)
}

func TestMCPResourceProjectIssuer(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.MCPResource(t)
	uri := "https://" + strings.ToLower(r.Name) + ".example.com/mcp"
	testacc.RunWithDestroyCheck(t, "descope_mcp_resource",
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["` + uri + `"]
				issuer_type = "project"
			`),
			Check: r.Check(map[string]any{
				"issuer_type":                  "project",
				"override_project_settings":    false,
				"dynamic_registration.flow_id": testacc.AttributeIsNotSet,
			}),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["` + uri + `"]
				issuer_type = "project"
				override_project_settings = true
				cimd = {
					domain_policies = [
						{ domain_pattern = "*.example.com", enabled = true },
					]
				}
			`),
			Check: r.Check(map[string]any{
				"issuer_type":               "project",
				"override_project_settings": true,
				"cimd.domain_policies.#":    "1",
			}),
		},
		resource.TestStep{
			ResourceName:            r.Path(),
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateIdFunc:       testacc.GenerateImportStateID(r.Path(), "project_id", "id"),
			ImportStateVerifyIgnore: []string{"deletion_protection"},
		},
	)
}

func TestResourceKeySessionTimeoutUnset(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(context.Background(), &diags)
	m := &res.ResourceKeySessionSettingsModel{KeySessionTokenExpiration: types.StringValue("1 hour")}
	m.SetValues(h, map[string]any{"keySessionTokenExpiration": float64(0), "keySessionTokenExpirationUnit": ""})
	require.True(t, m.KeySessionTokenExpiration.IsNull())
	m.SetValues(h, map[string]any{"keySessionTokenExpiration": float64(2), "keySessionTokenExpirationUnit": "hours"})
	require.Equal(t, "2 hours", m.KeySessionTokenExpiration.ValueString())
	data := (&res.ResourceKeySessionSettingsModel{KeyTemplateID: types.StringValue(""), KeySessionTokenExpiration: types.StringNull()}).Values(h)
	require.NotContains(t, data, "keySessionTokenExpiration")
	require.False(t, diags.HasError(), "unexpected error: %v", diags)
}

func TestResourceClientSessionSettingsValidation(t *testing.T) {
	testCases := []struct {
		name    string
		session string
		refresh string
		message string
	}{
		{"session shorter than refresh", "1 hour", "1 day", ""},
		{"session equal to refresh", "1 hour", "60 minutes", ""},
		{"session longer than refresh", "2 hours", "1 hour", "cannot be longer than the refresh_token_expiration"},
		{"only the session is set", "2 hours", "", ""},
		{"only the refresh is set", "", "5 minutes", ""},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := &res.ResourceClientSessionSettingsModel{SessionTokenExpiration: types.StringNull(), RefreshTokenExpiration: types.StringNull()}
			if tc.session != "" {
				m.SessionTokenExpiration = types.StringValue(tc.session)
			}
			if tc.refresh != "" {
				m.RefreshTokenExpiration = types.StringValue(tc.refresh)
			}
			diags := validate(t, m)
			if tc.message == "" {
				require.False(t, diags.HasError(), "unexpected error: %v", diags)
			} else {
				requireInvalid(t, diags, tc.message)
			}
		})
	}
}

func TestMCPResourceLegacyIssuerType(t *testing.T) {
	for _, settings := range []map[string]any{{"issuerType": ""}, {}} {
		var diags diag.Diagnostics
		m := &res.MCPResourceModel{}
		m.SetValues(helpers.NewHandler(context.Background(), &diags), map[string]any{"dynamicRegistrationSettings": settings})
		require.False(t, diags.HasError(), "unexpected error: %v", diags)
		require.Equal(t, "mcpServer", m.IssuerType.ValueString())
	}
}

func TestMCPResourceConfigErrors(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.MCPResource(t)
	testacc.Run(t,
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["https://mcp.example.com"]
			`),
			ExpectError: regexp.MustCompile(`"issuer_type" is required`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				tags = ["gateway"]
			`),
			ExpectError: regexp.MustCompile(`reserved`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["https://mcp.example.com"]
				issuer_type = "project"
				dynamic_registration = {}
			`),
			ExpectError: regexp.MustCompile(`issuer_type`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				cimd = {}
			`),
			ExpectError: regexp.MustCompile(`domain_policies`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				dynamic_registration = {}
			`),
			ExpectError: regexp.MustCompile(`login_page_url`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				login_page_url = "login.example.com"
			`),
			ExpectError: regexp.MustCompile(`login_page_url must be a valid URL`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				session_settings = {
					session_token_expiration = "1 minute"
				}
			`),
			ExpectError: regexp.MustCompile(`session_token_expiration`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				session_settings = {
					key_session_token_expiration = "60 days"
				}
			`),
			ExpectError: regexp.MustCompile(`key_session_token_expiration`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				session_settings = {
					refresh_token_expiration = "1 minute"
				}
			`),
			ExpectError: regexp.MustCompile(`refresh_token_expiration`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				session_settings = {
					inactivity_time = "5 minutes"
				}
			`),
			ExpectError: regexp.MustCompile(`inactivity_time`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				session_settings = {
					session_token_expiration = "2 hours"
					refresh_token_expiration = "1 hour"
				}
			`),
			ExpectError: regexp.MustCompile(`cannot be longer than`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				issuer_type = "mcpServer"
				uris = ["https://mcp.example.com"]
				login_page_url = "https://login.example.com"
				cimd = {
					domain_policies = [{ domain_pattern = "` + strings.Repeat("a", 501) + `", enabled = true }]
				}
			`),
			ExpectError: regexp.MustCompile(`domain_pattern`),
		},
	)
}
