package resource_test

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	res "github.com/descope/terraform-provider-descope/internal/models/resource"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

func validate(t *testing.T, validatable interface{ Validate(*helpers.Handler) }) diag.Diagnostics {
	t.Helper()
	diags := diag.Diagnostics{}
	validatable.Validate(helpers.NewHandler(context.Background(), &diags))
	return diags
}

func requireInvalid(t *testing.T, diags diag.Diagnostics, message string) {
	t.Helper()
	require.True(t, diags.HasError(), "expected a validation error containing %q", message)
	require.Contains(t, diags.Errors()[0].Detail(), message)
}

func TestResourceURIValidation(t *testing.T) {
	testCases := []struct {
		name    string
		uris    []string
		message string
	}{
		{"distinct uris", []string{"https://api.example.com", "https://api.example.com/v2"}, ""},
		{"path case is significant", []string{"https://api.example.com/V2", "https://api.example.com/v2"}, ""},
		{"leading whitespace", []string{" https://api.example.com"}, "whitespace"},
		{"trailing whitespace", []string{"https://api.example.com\t"}, "whitespace"},
		{"host case duplicate", []string{"https://API.example.com", "https://api.example.com"}, "same audience"},
		{"scheme case duplicate", []string{"HTTPS://api.example.com", "https://api.example.com"}, "same audience"},
		{"trailing slash duplicate", []string{"https://api.example.com/v2/", "https://api.example.com/v2"}, "same audience"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			api := validate(t, &res.APIResourceModel{URIs: strlistattr.Value(tc.uris)})
			mcp := validate(t, &res.MCPResourceModel{URIs: strlistattr.Value(tc.uris)})
			if tc.message == "" {
				require.False(t, api.HasError(), "unexpected error: %v", api)
				require.False(t, mcp.HasError(), "unexpected error: %v", mcp)
			} else {
				requireInvalid(t, api, tc.message)
				requireInvalid(t, mcp, tc.message)
			}
		})
	}
}

func TestAPIResource(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.APIResource(t)
	uri := "https://" + strings.ToLower(r.Name) + ".example.com"
	testacc.RunWithDestroyCheck(t, "descope_api_resource",
		// create with only the required fields, so the defaults are pinned
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["` + uri + `"]
			`),
			Check: r.Check(map[string]any{
				"id":                               testacc.AttributeIsSet,
				"project_id":                       projectID,
				"name":                             r.Name,
				"description":                      "",
				"uris.#":                           "1",
				"uris.0":                           uri,
				"permissions_scopes.#":             "0",
				"connections_scopes.#":             "0",
				"translation.connector_id":         testacc.AttributeIsNotSet,
				"rar_schemas.#":                    "0",
				"id_jag_target.%":                  testacc.AttributeIsNotSet,
				"session_settings.%":               testacc.AttributeIsNotSet,
				"id_jag_target.target_tenant":      testacc.AttributeIsNotSet,
				"session_settings.key_template_id": testacc.AttributeIsNotSet,
			}),
		},
		// populate every attribute and nested block
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				description = "orders api"
				uris = ["` + uri + `", "` + uri + `/v2"]
				permissions_scopes = [
					{ name = "orders:read", description = "Read orders" },
					{ name = "orders:write", description = "Write orders", optional = true },
				]
				connections_scopes = [
					{ name = "calendar", description = "Calendar access", values = ["calendar.read"] },
				]
				translation = {
					connector_id = "translator"
					source_language = "en"
					target_languages = ["fr", "de"]
				}
				rar_schemas = [
					{ type = "payment", schema = jsonencode({ type = "object", properties = { amount = { type = "string" } } }) },
				]
				id_jag_target = {
					authorization_server = "https://as.example.com"
					target_tenant = "acme"
				}
				session_settings = {
					key_session_token_expiration = "1 hour"
				}
			`),
			Check: r.Check(map[string]any{
				"description":                                   "orders api",
				"uris.#":                                        "2",
				"uris.0":                                        uri,
				"uris.1":                                        uri + "/v2",
				"permissions_scopes.#":                          "2",
				"permissions_scopes.0.name":                     "orders:read",
				"permissions_scopes.0.description":              "Read orders",
				"permissions_scopes.0.optional":                 false,
				"permissions_scopes.0.values.#":                 "0",
				"permissions_scopes.1.name":                     "orders:write",
				"permissions_scopes.1.optional":                 true,
				"connections_scopes.#":                          "1",
				"connections_scopes.0.name":                     "calendar",
				"connections_scopes.0.values.#":                 "1",
				"connections_scopes.0.values.0":                 "calendar.read",
				"translation.connector_id":                      "translator",
				"translation.source_language":                   "en",
				"translation.target_languages":                  []string{"fr", "de"},
				"rar_schemas.#":                                 "1",
				"rar_schemas.0.type":                            "payment",
				"id_jag_target.authorization_server":            "https://as.example.com",
				"id_jag_target.target_tenant":                   "acme",
				"session_settings.key_template_id":              "",
				"session_settings.key_session_token_expiration": "1 hour",
			}),
		},
		// reordering the uris is a change, and a block with only its defaults is still enabled
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["` + uri + `/v2", "` + uri + `"]
				id_jag_target = {
					authorization_server = "https://as.example.com"
				}
				session_settings = {}
			`),
			Check: r.Check(map[string]any{
				"description":                 "",
				"uris.0":                      uri + "/v2",
				"uris.1":                      uri,
				"permissions_scopes.#":        "0",
				"connections_scopes.#":        "0",
				"translation.connector_id":    testacc.AttributeIsNotSet,
				"rar_schemas.#":               "0",
				"id_jag_target.target_tenant": "",
				"session_settings.key_session_token_expiration": testacc.AttributeIsNotSet,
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
				uris = ["` + uri + `"]
			`),
			Check: r.Check(map[string]any{
				"uris.#":                           "1",
				"id_jag_target.target_tenant":      testacc.AttributeIsNotSet,
				"session_settings.key_template_id": testacc.AttributeIsNotSet,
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

func TestAPIResourceRestrictedAccess(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.APIResource(t)
	config := r.Config(`
		project_id = "` + projectID + `"
		uris = ["https://` + strings.ToLower(r.Name) + `.example.com"]
	`)
	var id string
	setAccess := func(user, client string) func() {
		return func() {
			body := testacc.OutOfBandGet(t, projectID, "/v1/mgmt/resource/load", map[string]string{"id": id})
			entity, ok := body["resource"].(map[string]any)
			require.True(t, ok, "expected a resource in the response: %v", body)
			entity["userAccess"] = user
			entity["clientAccess"] = client
			testacc.OutOfBandPost(t, projectID, "/v1/mgmt/resource/update", map[string]any{"resource": entity})
		}
	}
	testacc.RunWithDestroyCheck(t, "descope_api_resource",
		resource.TestStep{
			Config: config,
			Check: r.Check(map[string]any{
				"id": func(value string) error {
					id = value
					return nil
				},
			}),
		},
		// a resource whose access was restricted outside Terraform cannot be managed
		resource.TestStep{
			PreConfig:   setAccess("deny", "allow"),
			Config:      config,
			ExpectError: regexp.MustCompile(`user access is "deny"`),
		},
		resource.TestStep{
			PreConfig:   setAccess("", "allowViaPolicy"),
			Config:      config,
			ExpectError: regexp.MustCompile(`client access is "allowViaPolicy"`),
		},
		resource.TestStep{
			PreConfig: setAccess("allow", ""),
			Config:    config,
		},
	)
}

func TestAPIResourceLegacyURI(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Skipping acceptance test that creates a resource through the management API before it runs")
	}
	projectID := testacc.ProjectID(t)
	r := testacc.APIResource(t)
	uri := "https://" + strings.ToLower(r.Name) + ".example.com"
	load := func(id string) map[string]any {
		body := testacc.OutOfBandGet(t, projectID, "/v1/mgmt/resource/load", map[string]string{"id": id})
		entity, ok := body["resource"].(map[string]any)
		require.True(t, ok, "expected a resource in the response: %v", body)
		return entity
	}
	created := testacc.OutOfBandPostData(t, projectID, "/v1/mgmt/resource/create", map[string]any{"name": r.Name, "type": "api", "uri": uri})
	entity, ok := created["resource"].(map[string]any)
	require.True(t, ok, "expected a resource in the response: %v", created)
	id, _ := entity["id"].(string)
	require.NotEmpty(t, id)
	require.Equal(t, uri, load(id)["uri"])
	testacc.RunWithDestroyCheck(t, "descope_api_resource",
		// an update of a resource made with only the deprecated uri field empties it and keeps the audience
		resource.TestStep{
			Config: `
				import {
					to = ` + r.Path() + `
					id = "` + projectID + `/` + id + `"
				}
			` + r.Config(`
				project_id = "`+projectID+`"
				description = "adopted"
				uris = ["`+uri+`"]
			`),
			Check: r.Check(map[string]any{
				"uris.#": "1",
				"uris.0": func(_ string) error {
					stored := load(id)
					require.Equal(t, "", stored["uri"])
					require.Equal(t, []any{uri}, stored["uris"])
					require.Equal(t, "adopted", stored["description"])
					return nil
				},
			}),
		},
	)
}

func TestAPIResourceValidation(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.APIResource(t)
	testacc.Run(t,
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = []
			`),
			ExpectError: regexp.MustCompile(`at least 1 elements`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["https://API.example.com/", "https://api.example.com"]
			`),
			ExpectError: regexp.MustCompile(`same audience`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["https://api.example.com"]
				session_settings = {
					key_session_token_expiration = "1 minute"
				}
			`),
			ExpectError: regexp.MustCompile(`key_session_token_expiration`),
		},
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				uris = ["https://api.example.com"]
				id_jag_target = {
					authorization_server = "as.example.com"
				}
			`),
			ExpectError: regexp.MustCompile(`authorization_server must be a valid URL`),
		},
	)
}
