package gateway_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/gateway"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/stretchr/testify/require"
)

func validateString(t *testing.T, attributes map[string]schema.Attribute, name, value string) diag.Diagnostics {
	t.Helper()
	attribute, ok := attributes[name].(schema.StringAttribute)
	require.True(t, ok, "expected %s to be a string attribute", name)
	diags := diag.Diagnostics{}
	for _, v := range attribute.Validators {
		response := validator.StringResponse{}
		v.ValidateString(context.Background(), validator.StringRequest{Path: path.Root(name), ConfigValue: types.StringValue(value)}, &response)
		diags.Append(response.Diagnostics...)
	}
	return diags
}

func TestGatewayBaseURLValidation(t *testing.T) {
	testCases := []struct {
		value string
		valid bool
	}{
		{"https://gateway.example.com", true},
		{"http://localhost:8080", true},
		{"HTTPS://Gateway.example.com", true},
		{"https://[::1]:8080", true},
		{"https://gateway.example.com/", false},
		{"https://gateway.example.com/mcp", false},
		{"https://gateway.example.com?a=b", false},
		{"https://gateway.example.com#a", false},
		{"https://user@gateway.example.com", false},
		{" https://gateway.example.com", false},
		{"https://gateway.example.com ", false},
		{"ftp://gateway.example.com", false},
		{"gateway.example.com", false},
		{"https://", false},
		{"", false},
	}
	for _, tc := range testCases {
		t.Run(tc.value, func(t *testing.T) {
			diags := validateString(t, gateway.GatewayAttributes, "base_url", tc.value)
			require.Equal(t, tc.valid, !diags.HasError(), "unexpected result: %v", diags)
		})
	}
}

func TestGatewaySecretIsKept(t *testing.T) {
	diags := diag.Diagnostics{}
	h := helpers.NewHandler(context.Background(), &diags)
	created := &gateway.GatewayModel{ClientSecret: types.StringUnknown()}
	created.SetValues(h, map[string]any{"clientSecret": "created"})
	require.Equal(t, stringattr.Value("created"), created.ClientSecret)
	created.SetValues(h, map[string]any{"clientSecret": ""})
	require.Equal(t, stringattr.Value("created"), created.ClientSecret)
	require.False(t, diags.HasError())
}

func TestGateway(t *testing.T) {
	projectID := testacc.ProjectID(t)
	g := testacc.Gateway(t)
	rt := testacc.GatewayRoute(t)
	url := "https://" + strings.ToLower(g.Name) + ".example.com"
	protected := *g
	protected.Defaults = nil
	var id, secret string
	route := rt.Config(`
		project_id = "` + projectID + `"
		gateway_id = ` + g.Path() + `.id
		type = "custom"
		slug = "tools"
		server_url = "https://tools.example.com/mcp"
	`)
	config := `
		data "descope_gateway_config" "test" {
			project_id = "` + projectID + `"
			gateway_id = ` + g.Path() + `.id
			depends_on = [` + rt.Path() + `]
		}
	`
	testacc.RunWithDestroyCheck(t, "descope_gateway",
		// create with only the required fields and read the configuration of the deployed gateway
		resource.TestStep{
			Config: g.Config(`
				project_id = "`+projectID+`"
				base_url = "`+url+`"
			`) + route + config,
			Check: resource.ComposeAggregateTestCheckFunc(
				g.Check(map[string]any{
					"id": func(value string) error {
						id = value
						return nil
					},
					"project_id":  projectID,
					"name":        g.Name,
					"description": "",
					"base_url":    url,
					"client_id":   testacc.AttributeIsSet,
					"client_secret": func(value string) error {
						secret = value
						require.NotEmpty(t, value)
						return nil
					},
				}),
				resource.TestCheckResourceAttrWith("data.descope_gateway_config.test", "yaml", func(value string) error {
					require.Contains(t, value, url)
					require.Contains(t, value, "tools")
					require.Contains(t, value, "https://tools.example.com/mcp")
					require.NotContains(t, value, secret)
					return nil
				}),
			),
		},
		// update in place and keep the secret
		resource.TestStep{
			Config: g.Config(`
				project_id = "`+projectID+`"
				base_url = "`+url+`"
				description = "agents"
			`) + route + config,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(g.Path(), plancheck.ResourceActionUpdate),
			}},
			Check: g.Check(map[string]any{
				"id":          func(value string) error { require.Equal(t, id, value); return nil },
				"description": "agents",
				"client_secret": func(value string) error {
					require.Equal(t, secret, value)
					return nil
				},
			}),
		},
		resource.TestStep{
			ResourceName:            g.Path(),
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateIdFunc:       testacc.GenerateImportStateID(g.Path(), "project_id", "id"),
			ImportStateVerifyIgnore: []string{"deletion_protection", "client_secret"},
		},
		// protected by default, so a new base url is refused
		resource.TestStep{
			Config: protected.Config(`
				project_id = "` + projectID + `"
				base_url = "` + url + `"
			`),
		},
		resource.TestStep{
			Config: protected.Config(`
				project_id = "` + projectID + `"
				base_url = "` + url + `:8443"
			`),
			ExpectError: regexp.MustCompile(`Deletion Protection Enabled`),
		},
		// unprotected first, and then replaced with a new client
		resource.TestStep{
			Config: g.Config(`
				project_id = "` + projectID + `"
				base_url = "` + url + `"
			`),
		},
		resource.TestStep{
			Config: g.Config(`
				project_id = "` + projectID + `"
				base_url = "` + url + `:8443"
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(g.Path(), plancheck.ResourceActionDestroyBeforeCreate),
			}},
			Check: g.Check(map[string]any{
				"base_url": url + ":8443",
				"client_secret": func(value string) error {
					require.NotEmpty(t, value)
					require.NotEqual(t, secret, value)
					return nil
				},
			}),
		},
	)
}
