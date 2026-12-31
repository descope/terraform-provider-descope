package apps_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestSAMLApp(t *testing.T) {
	projectID := testacc.ProjectID(t)
	a := testacc.SAMLApp(t)
	r := testacc.Role(t)
	project := `project_id = "` + projectID + `"`

	var appID string
	captureID := func(s string) error {
		appID = s
		return nil
	}
	sameID := func(s string) error {
		if s != appID {
			return fmt.Errorf("expected id to be preserved as %s, got %s", appID, s)
		}
		return nil
	}

	attribute := customAttributeName(a)
	createStep := resource.TestStep{
		PreConfig: defineCustomAttribute(t, projectID, attribute),
		Config: a.Config(project,
			`deletion_protection = false`,
			`manual_configuration = {
				acs_url = "https://sp.example.com/acs"
				entity_id = "sp-entity"
			}`,
			`dark_logo = "https://example.com/dark.png"`,
			`custom_attributes = jsonencode({ `+attribute+` = "one" })`,
			`attribute_mapping = [{ name = "email", value = "user.email", type = "urn:oasis:names:tc:SAML:2.0:attrname-format:basic" }]`,
		),
		Check: a.Check(map[string]any{
			"id":                               captureID,
			"project_id":                       projectID,
			"name":                             a.Name,
			"disabled":                         false,
			"dark_logo":                        "https://example.com/dark.png",
			"custom_attributes":                `{"` + attribute + `":"one"}`,
			"attribute_mapping.0.type":         "urn:oasis:names:tc:SAML:2.0:attrname-format:basic",
			"created_time":                     testacc.AttributeMatchesPattern(`^[1-9][0-9]*$`),
			"idp_certificate":                  testacc.AttributeIsSet,
			"idp_metadata_url":                 testacc.AttributeIsSet,
			"idp_entity_id":                    testacc.AttributeIsSet,
			"idp_sso_url":                      testacc.AttributeIsSet,
			"login_page_url":                   testacc.AttributeIsSet,
			"manual_configuration.acs_url":     "https://sp.example.com/acs",
			"manual_configuration.entity_id":   "sp-entity",
			"manual_configuration.certificate": "",
			"subject_name_id_type":             "",
			"default_signature_algorithm":      "",
			"logout_redirect_url":              "",
			"error_redirect_url":               "",
			"idp_logout_url":                   testacc.AttributeIsSet,
			"single_logout_enabled":            false,
			"sp_single_logout_url":             "",
			"sp_single_logout_binding":         "",
			"single_logout_propagation":        "",
			"single_logout_scope":              "",
			"notify_on_force_logout":           false,
		}),
	}

	a.Name += "-renamed"
	updateStep := resource.TestStep{
		Config: r.Config(project) + a.Config(project,
			`deletion_protection = false`,
			`dark_logo = "https://example.com/dark2.png"`,
			`custom_attributes = jsonencode({ `+attribute+` = "two" })`,
			`groups_mapping = [{
				name = "grp"
				type = "urn:oasis:names:tc:SAML:2.0:attrname-format:basic"
				filter_type = "roles"
				value = "grp-value"
				roles = [{ id = `+r.Path()+`.id, name = `+r.Path()+`.name }]
			}]`,
			`manual_configuration = {
				acs_url = "https://sp.example.com/acs2"
				entity_id = "sp-entity-2"
			}`,
			`acs_allowed_callback_urls = ["https://sp.example.com/*"]`,
			`subject_name_id_type = "email"`,
			`default_signature_algorithm = "sha256"`,
			`default_relay_state = "https://sp.example.com/home"`,
			`attribute_mapping = [{ name = "email", value = "user.email", type = "urn:oasis:names:tc:SAML:2.0:attrname-format:uri" }]`,
			`force_authentication = true`,
			`logout_redirect_url = "https://sp.example.com/logout"`,
			`error_redirect_url = "https://sp.example.com/error"`,
			`single_logout_enabled = true`,
			`sp_single_logout_url = "https://example.com/slo"`,
			`sp_single_logout_binding = "soap"`,
			`single_logout_propagation = "none"`,
			`single_logout_scope = "allSessions"`,
			`notify_on_force_logout = true`,
		),
		Check: a.Check(map[string]any{
			"id":                             sameID,
			"name":                           a.Name,
			"manual_configuration.acs_url":   "https://sp.example.com/acs2",
			"manual_configuration.entity_id": "sp-entity-2",
			"acs_allowed_callback_urls":      []string{"https://sp.example.com/*"},
			"subject_name_id_type":           "email",
			"default_signature_algorithm":    "sha256",
			"default_relay_state":            "https://sp.example.com/home",
			"attribute_mapping.0.name":       "email",
			"attribute_mapping.0.value":      "user.email",
			"attribute_mapping.0.type":       "urn:oasis:names:tc:SAML:2.0:attrname-format:uri",
			"dark_logo":                      "https://example.com/dark2.png",
			"custom_attributes":              `{"` + attribute + `":"two"}`,
			"groups_mapping.0.name":          "grp",
			"groups_mapping.0.filter_type":   "roles",
			"groups_mapping.0.roles.0.name":  r.Name,
			"force_authentication":           true,
			"logout_redirect_url":            "https://sp.example.com/logout",
			"error_redirect_url":             "https://sp.example.com/error",
			"idp_logout_url":                 testacc.AttributeIsSet,
			"single_logout_enabled":          true,
			"sp_single_logout_url":           "https://example.com/slo",
			"sp_single_logout_binding":       "soap",
			"single_logout_propagation":      "none",
			"single_logout_scope":            "allSessions",
			"notify_on_force_logout":         true,
		}),
	}

	dynamicStep := resource.TestStep{
		Config: a.Config(project,
			`deletion_protection = false`,
			`dynamic_configuration = {
				metadata_url = "https://example.com/metadata"
			}`,
			`single_logout_enabled = true`,
		),
		Check: a.Check(map[string]any{
			"id":                                 sameID,
			"dynamic_configuration.metadata_url": "https://example.com/metadata",
			"dark_logo":                          "",
			"custom_attributes":                  "{}",
			"attribute_mapping.#":                0,
			"groups_mapping.#":                   0,
			"logout_redirect_url":                "",
			"error_redirect_url":                 "",
			"single_logout_enabled":              true,
			"sp_single_logout_url":               "",
			"sp_single_logout_binding":           "",
			"single_logout_propagation":          "",
			"single_logout_scope":                "",
			"notify_on_force_logout":             false,
		}),
	}

	importStep := resource.TestStep{
		ResourceName:            a.Path(),
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateIdFunc:       testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
		ImportStateVerifyIgnore: []string{"deletion_protection"},
	}

	testacc.RunWithDestroyCheck(t, "descope_saml_app", createStep, updateStep, importStep, dynamicStep, importStep)
}

func TestSAMLAppInvalid(t *testing.T) {
	projectID := testacc.ProjectID(t)
	a := testacc.SAMLApp(t)
	project := `project_id = "` + projectID + `"`

	testacc.Run(t,
		resource.TestStep{
			Config:      a.Config(project),
			ExpectError: regexp.MustCompile(`Missing Attribute Value`),
		},
		resource.TestStep{
			Config: a.Config(project,
				`dynamic_configuration = {
					metadata_url = "https://sp.example.com/metadata"
				}`,
				`manual_configuration = {
					acs_url = "https://sp.example.com/acs"
					entity_id = "sp-entity"
				}`,
			),
			ExpectError: regexp.MustCompile(`Conflicting Attribute Values`),
		},
		resource.TestStep{
			Config: a.Config(project,
				`manual_configuration = {
					acs_url = "https://sp.example.com/acs"
					entity_id = "sp-entity"
				}`,
				`single_logout_enabled = true`,
			),
			ExpectError: regexp.MustCompile(`sp_single_logout_url\s+attribute\s+must\s+be\s+set`),
		},
		resource.TestStep{
			Config: a.Config(project,
				`manual_configuration = {
					acs_url = "https://sp.example.com/acs"
					entity_id = "sp-entity"
				}`,
				`single_logout_enabled = true`,
				`sp_single_logout_url = "http://sp.example.com/slo"`,
				`sp_single_logout_binding = "soap"`,
			),
			ExpectError: regexp.MustCompile(`must\s+use\s+https`),
		},
	)
}

func TestSAMLAppOutOfBandDeletion(t *testing.T) {
	projectID := testacc.ProjectID(t)
	a := testacc.SAMLApp(t)
	config := a.Config(`project_id = "`+projectID+`"`,
		`deletion_protection = false`,
		`manual_configuration = {
			acs_url = "https://sp.example.com/acs"
			entity_id = "sp-entity"
		}`,
	)

	var appID string
	testacc.Run(t,
		resource.TestStep{
			Config: config,
			Check: a.Check(map[string]any{
				"name": a.Name,
				"id": func(s string) error {
					appID = s
					return nil
				},
			}),
		},
		resource.TestStep{
			PreConfig: func() {
				testacc.OutOfBandPost(t, projectID, "/v1/mgmt/sso/idp/app/delete", map[string]any{"id": appID})
			},
			Config: config,
			Check: a.Check(map[string]any{
				"name": a.Name,
				"id": func(s string) error {
					if s == appID {
						return fmt.Errorf("expected the app to be re-created with a new id, got the same id %s", s)
					}
					return nil
				},
			}),
		},
		resource.TestStep{
			Config:        config,
			ResourceName:  a.Path(),
			ImportState:   true,
			ImportStateId: projectID + "/bogusbogusbogusbogus",
			ExpectError:   regexp.MustCompile(`Error reading saml_app`),
		},
	)
}
