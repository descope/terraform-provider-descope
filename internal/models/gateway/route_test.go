package gateway_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/gateway"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/stretchr/testify/require"
)

func TestGatewayRouteFieldValidation(t *testing.T) {
	set, unknown := stringattr.Value("value"), types.StringUnknown()
	testCases := []struct {
		name    string
		model   gateway.GatewayRouteModel
		message string
	}{
		{"resource", gateway.GatewayRouteModel{Type: stringattr.Value("resource"), ResourceID: set}, ""},
		{"resource with schema", gateway.GatewayRouteModel{Type: stringattr.Value("resource"), ResourceID: set, OpenAPISchemaURL: set}, ""},
		{"resource with unknown id", gateway.GatewayRouteModel{Type: stringattr.Value("resource"), ResourceID: unknown}, ""},
		{"resource without id", gateway.GatewayRouteModel{Type: stringattr.Value("resource")}, "resource_id attribute is required"},
		{"resource with catalog", gateway.GatewayRouteModel{Type: stringattr.Value("resource"), ResourceID: set, CatalogID: set}, "catalog_id attribute cannot be set"},
		{"resource with app", gateway.GatewayRouteModel{Type: stringattr.Value("resource"), ResourceID: set, OutboundAppID: set}, "outbound_app_id attribute cannot be set"},
		{"resource with url", gateway.GatewayRouteModel{Type: stringattr.Value("resource"), ResourceID: set, ServerURL: set}, "server_url attribute cannot be set"},
		{"catalog", gateway.GatewayRouteModel{Type: stringattr.Value("catalog"), CatalogID: set, OutboundAppID: set}, ""},
		{"catalog without id", gateway.GatewayRouteModel{Type: stringattr.Value("catalog"), OutboundAppID: set}, "catalog_id attribute is required"},
		{"catalog without app", gateway.GatewayRouteModel{Type: stringattr.Value("catalog"), CatalogID: set}, "outbound_app_id attribute is required"},
		{"catalog with resource", gateway.GatewayRouteModel{Type: stringattr.Value("catalog"), CatalogID: set, OutboundAppID: set, ResourceID: set}, "resource_id attribute cannot be set"},
		{"catalog with schema", gateway.GatewayRouteModel{Type: stringattr.Value("catalog"), CatalogID: set, OutboundAppID: set, OpenAPISchemaURL: set}, "open_api_schema_url attribute cannot be set"},
		{"custom", gateway.GatewayRouteModel{Type: stringattr.Value("custom"), ServerURL: set}, ""},
		{"custom without url", gateway.GatewayRouteModel{Type: stringattr.Value("custom")}, "server_url attribute is required"},
		{"custom with app", gateway.GatewayRouteModel{Type: stringattr.Value("custom"), ServerURL: set, OutboundAppID: set}, "outbound_app_id attribute cannot be set"},
		{"unknown type", gateway.GatewayRouteModel{Type: unknown, ServerURL: set, ResourceID: set}, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			diags := diag.Diagnostics{}
			tc.model.Validate(helpers.NewHandler(context.Background(), &diags))
			if tc.message == "" {
				require.False(t, diags.HasError(), "unexpected error: %v", diags)
				return
			}
			require.True(t, diags.HasError(), "expected a validation error containing %q", tc.message)
			require.Contains(t, diags.Errors()[0].Detail(), tc.message)
		})
	}
}

func TestGatewayRouteAttributeValidation(t *testing.T) {
	testCases := []struct {
		attribute string
		value     string
		valid     bool
	}{
		{"slug", "tools", true},
		{"slug", "tools.v2-beta", true},
		{"slug", strings.Repeat("a", 63), true},
		{"slug", strings.Repeat("a", 64), false},
		{"slug", "Tools", false},
		{"slug", "-tools", false},
		{"slug", "tools.", false},
		{"slug", "a..b", false},
		{"slug", "my_tools", false},
		{"slug", "", false},
		{"type", "custom", true},
		{"type", "descope", false},
	}
	for _, tc := range testCases {
		t.Run(tc.attribute+" "+tc.value, func(t *testing.T) {
			diags := validateString(t, gateway.GatewayRouteAttributes, tc.attribute, tc.value)
			require.Equal(t, tc.valid, !diags.HasError(), "unexpected result: %v", diags)
		})
	}
}

func TestGatewayRouteOutboundAppScopes(t *testing.T) {
	testCases := []struct {
		name     string
		data     map[string]any
		expected []string
	}{
		{"scopes", map[string]any{"outboundAppScopes": []any{"repo", "read:org"}}, []string{"repo", "read:org"}},
		{"empty", map[string]any{"outboundAppScopes": []any{}}, []string{}},
		{"null", map[string]any{"outboundAppScopes": nil}, []string{}},
		{"missing", map[string]any{}, []string{}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			diags := diag.Diagnostics{}
			h := helpers.NewHandler(context.Background(), &diags)
			model := gateway.GatewayRouteModel{}
			model.SetValues(h, tc.data)
			require.False(t, diags.HasError(), "unexpected error: %v", diags)
			require.True(t, strsetattr.Value(tc.expected).Equal(model.OutboundAppScopes), "unexpected scopes: %v", model.OutboundAppScopes)
			require.NotContains(t, model.Values(h), "outboundAppScopes")
		})
	}
}

func gatewayConfig(projectID string, g *testacc.Resource) string {
	return g.Config(`
		project_id = "` + projectID + `"
		base_url = "https://` + strings.ToLower(g.Name) + `.example.com"
	`)
}

func TestGatewayRouteCustom(t *testing.T) {
	projectID := testacc.ProjectID(t)
	g := testacc.Gateway(t)
	r := testacc.GatewayRoute(t)
	renamed := *r
	renamed.Name += "-renamed"
	base := gatewayConfig(projectID, g)
	var id string
	testacc.RunWithDestroyCheck(t, "descope_gateway_route",
		resource.TestStep{
			Config: base + r.Config(`
				project_id = "`+projectID+`"
				gateway_id = `+g.Path()+`.id
				type = "custom"
				slug = "tools"
				server_url = "https://tools.example.com/mcp"
			`),
			Check: r.Check(map[string]any{
				"id": func(value string) error {
					id = value
					return nil
				},
				"project_id":          projectID,
				"name":                r.Name,
				"type":                "custom",
				"slug":                "tools",
				"server_url":          "https://tools.example.com/mcp",
				"resource_id":         "",
				"catalog_id":          "",
				"outbound_app_id":     "",
				"outbound_app_scopes": []string{},
				"open_api_schema_url": "",
			}),
		},
		// renaming keeps the route
		resource.TestStep{
			Config: base + renamed.Config(`
				project_id = "`+projectID+`"
				gateway_id = `+g.Path()+`.id
				type = "custom"
				slug = "tools"
				server_url = "https://tools.example.com/mcp"
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(r.Path(), plancheck.ResourceActionUpdate),
			}},
			Check: r.Check(map[string]any{
				"id":   func(value string) error { require.Equal(t, id, value); return nil },
				"name": renamed.Name,
			}),
		},
		resource.TestStep{
			ResourceName:      r.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(r.Path(), "project_id", "id"),
		},
		// a new slug or server replaces the route
		resource.TestStep{
			Config: base + r.Config(`
				project_id = "`+projectID+`"
				gateway_id = `+g.Path()+`.id
				type = "custom"
				slug = "tools-v2"
				server_url = "https://tools.example.com/v2/mcp"
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(r.Path(), plancheck.ResourceActionDestroyBeforeCreate),
			}},
			Check: r.Check(map[string]any{
				"id":         func(value string) error { require.NotEqual(t, id, value); return nil },
				"slug":       "tools-v2",
				"server_url": "https://tools.example.com/v2/mcp",
			}),
		},
	)
}

func TestGatewayRouteResource(t *testing.T) {
	projectID := testacc.ProjectID(t)
	g := testacc.Gateway(t)
	mcp := testacc.MCPResource(t)
	api := testacc.APIResource(t)
	mcpRoute := testacc.GatewayRoute(t)
	mcpRoute.ID = "mcp"
	apiRoute := testacc.GatewayRoute(t)
	apiRoute.ID = "api"
	base := gatewayConfig(projectID, g) + mcp.Config(`
		project_id = "`+projectID+`"
		uris = ["https://mcp-`+strings.ToLower(mcp.Name)+`.example.com"]
		issuer_type = "mcpServer"
	`) + api.Config(`
		project_id = "`+projectID+`"
		uris = ["https://api-`+strings.ToLower(api.Name)+`.example.com"]
	`) + mcpRoute.Config(`
		project_id = "`+projectID+`"
		gateway_id = `+g.Path()+`.id
		type = "resource"
		slug = "mcp"
		resource_id = `+mcp.Path()+`.id
	`)
	apiConfig := func(schemaURL string) string {
		return base + apiRoute.Config(`
			project_id = "`+projectID+`"
			gateway_id = `+g.Path()+`.id
			type = "resource"
			slug = "api"
			resource_id = `+api.Path()+`.id
			open_api_schema_url = "`+schemaURL+`"
		`)
	}
	testacc.RunWithDestroyCheck(t, "descope_gateway_route",
		resource.TestStep{
			Config: apiConfig("https://api.example.com/openapi.json"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrPair(mcpRoute.Path(), "resource_id", mcp.Path(), "id"),
				resource.TestCheckResourceAttrPair(apiRoute.Path(), "resource_id", api.Path(), "id"),
				mcpRoute.Check(map[string]any{"server_url": "", "open_api_schema_url": ""}),
				apiRoute.Check(map[string]any{"server_url": "", "open_api_schema_url": "https://api.example.com/openapi.json"}),
			),
		},
		// the schema url can change in place
		resource.TestStep{
			Config: apiConfig("https://api.example.com/v2/openapi.json"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(apiRoute.Path(), plancheck.ResourceActionUpdate),
				plancheck.ExpectResourceAction(mcpRoute.Path(), plancheck.ResourceActionNoop),
			}},
			Check: apiRoute.Check(map[string]any{"open_api_schema_url": "https://api.example.com/v2/openapi.json"}),
		},
		resource.TestStep{
			ResourceName:      apiRoute.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(apiRoute.Path(), "project_id", "id"),
		},
	)
}

func TestGatewayRouteCatalog(t *testing.T) {
	projectID := testacc.ProjectID(t)
	g := testacc.Gateway(t)
	app := testacc.OutboundApp(t)
	r := testacc.GatewayRoute(t)
	renamed := *r
	renamed.Name += "-renamed"
	base := gatewayConfig(projectID, g) + app.Config(`
		project_id = "`+projectID+`"
		client_id = "client"
		client_secret = "not-a-real-secret"
		authorization_url = "https://github.com/login/oauth/authorize"
		token_url = "https://github.com/login/oauth/access_token"
		default_scopes = ["repo", "read:org"]
	`)
	routeConfig := func(r *testacc.Resource) string {
		return base + r.Config(`
			project_id = "`+projectID+`"
			gateway_id = `+g.Path()+`.id
			type = "catalog"
			slug = "github"
			catalog_id = "github"
			outbound_app_id = `+app.Path()+`.id
		`)
	}
	testacc.RunWithDestroyCheck(t, "descope_gateway_route",
		resource.TestStep{
			Config: routeConfig(r),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrPair(r.Path(), "outbound_app_id", app.Path(), "id"),
				r.Check(map[string]any{"catalog_id": "github", "outbound_app_scopes": []string{"repo", "read:org"}, "server_url": "", "resource_id": ""}),
			),
		},
		// renaming keeps the scopes
		resource.TestStep{
			Config: routeConfig(&renamed),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(r.Path(), plancheck.ResourceActionUpdate),
			}},
			Check: r.Check(map[string]any{"name": renamed.Name, "outbound_app_scopes": []string{"repo", "read:org"}}),
		},
		resource.TestStep{
			ResourceName:      r.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(r.Path(), "project_id", "id"),
		},
	)
}

func TestGatewayRouteReplaceTriggers(t *testing.T) {
	projectID := testacc.ProjectID(t)
	g := testacc.Gateway(t)
	mcp := testacc.MCPResource(t)
	app := testacc.OutboundApp(t)
	mcpRoute := testacc.GatewayRoute(t)
	mcpRoute.ID = "mcp"
	appRoute := testacc.GatewayRoute(t)
	appRoute.ID = "app"
	host := "https://" + strings.ToLower(mcp.Name) + ".example.com"
	config := func(path, scopes string) string {
		return gatewayConfig(projectID, g) + mcp.Config(`
			project_id = "`+projectID+`"
			uris = ["`+host+path+`"]
			issuer_type = "mcpServer"
		`) + app.Config(`
			project_id = "`+projectID+`"
			client_id = "client"
			client_secret = "not-a-real-secret"
			authorization_url = "https://github.com/login/oauth/authorize"
			token_url = "https://github.com/login/oauth/access_token"
			default_scopes = `+scopes+`
		`) + mcpRoute.Config(`
			project_id = "`+projectID+`"
			gateway_id = `+g.Path()+`.id
			type = "resource"
			slug = "mcp"
			resource_id = `+mcp.Path()+`.id
			lifecycle {
				replace_triggered_by = [`+mcp.Path()+`.uris]
			}
		`) + appRoute.Config(`
			project_id = "`+projectID+`"
			gateway_id = `+g.Path()+`.id
			type = "catalog"
			slug = "github"
			catalog_id = "github"
			outbound_app_id = `+app.Path()+`.id
			lifecycle {
				replace_triggered_by = [`+app.Path()+`.default_scopes]
			}
		`)
	}
	stored := func(field string, want any) func(string) error {
		return func(id string) error {
			require.Equal(t, want, testacc.OutOfBandGet(t, projectID, "/v1/mgmt/gateway/route", map[string]string{"id": id})[field])
			return nil
		}
	}
	testacc.RunWithDestroyCheck(t, "descope_gateway_route",
		resource.TestStep{
			Config: config("/v1", `["repo"]`),
			Check: resource.ComposeAggregateTestCheckFunc(
				mcpRoute.Check(map[string]any{"id": stored("serverUrl", host+"/v1")}),
				appRoute.Check(map[string]any{"id": stored("outboundAppScopes", []any{"repo"}), "outbound_app_scopes": []string{"repo"}}),
			),
		},
		// the routes copy these values when they are created, so they are recreated to pick up the new ones
		resource.TestStep{
			Config: config("/v2", `["read:org"]`),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(mcpRoute.Path(), plancheck.ResourceActionDestroyBeforeCreate),
				plancheck.ExpectResourceAction(appRoute.Path(), plancheck.ResourceActionDestroyBeforeCreate),
			}},
			Check: resource.ComposeAggregateTestCheckFunc(
				mcpRoute.Check(map[string]any{"id": stored("serverUrl", host+"/v2")}),
				appRoute.Check(map[string]any{"id": stored("outboundAppScopes", []any{"read:org"}), "outbound_app_scopes": []string{"read:org"}}),
			),
		},
	)
}

func TestGatewayRouteUnknownCatalogServer(t *testing.T) {
	projectID := testacc.ProjectID(t)
	g := testacc.Gateway(t)
	app := testacc.OutboundApp(t)
	r := testacc.GatewayRoute(t)
	testacc.Run(t,
		// the backend knows which servers are in the catalog, so an unknown one only fails when it is applied
		resource.TestStep{
			Config: gatewayConfig(projectID, g) + app.Config(`
				project_id = "`+projectID+`"
				default_scopes = ["repo"]
			`) + r.Config(`
				project_id = "`+projectID+`"
				gateway_id = `+g.Path()+`.id
				type = "catalog"
				slug = "unknown"
				catalog_id = "no-such-server"
				outbound_app_id = `+app.Path()+`.id
			`),
			ExpectError: regexp.MustCompile(`(?s)Invalid gateway_route configuration.*unknown catalog server`),
		},
	)
}

func TestGatewayRouteInvalidConfig(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.GatewayRoute(t)
	testacc.Run(t,
		resource.TestStep{
			Config: r.Config(`
				project_id = "` + projectID + `"
				gateway_id = "gateway"
				type = "catalog"
				slug = "github"
				catalog_id = "github"
			`),
			ExpectError: regexp.MustCompile(`outbound_app_id attribute is required`),
		},
	)
}
