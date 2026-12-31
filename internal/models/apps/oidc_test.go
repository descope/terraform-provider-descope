package apps_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/apps"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestOIDCAppClientSecretPlan(t *testing.T) {
	testCases := []struct {
		name       string
		clientType types.String
		config     types.String
		state      types.String
		plan       types.String
		expected   types.String
	}{
		{"config secret is kept", types.StringValue("confidential"), types.StringValue("imported"), types.StringNull(), types.StringValue("imported"), types.StringValue("imported")},
		{"existing secret is kept", types.StringValue("confidential"), types.StringNull(), types.StringValue("s3cr3t"), types.StringValue("s3cr3t"), types.StringValue("s3cr3t")},
		{"confidential create is generated", types.StringValue("confidential"), types.StringNull(), types.StringNull(), types.StringUnknown(), types.StringUnknown()},
		{"switch to confidential expects a new secret", types.StringValue("confidential"), types.StringNull(), types.StringValue(""), types.StringValue(""), types.StringUnknown()},
		{"unknown type expects a new secret", types.StringUnknown(), types.StringNull(), types.StringValue(""), types.StringValue(""), types.StringUnknown()},
		{"legacy type has no secret", types.StringValue(""), types.StringNull(), types.StringValue(""), types.StringValue(""), types.StringValue("")},
		{"public type has no secret", types.StringValue("public"), types.StringNull(), types.StringValue(""), types.StringValue(""), types.StringValue("")},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			plan := &apps.OIDCAppModel{ClientType: tc.clientType, ClientSecret: tc.plan}
			plan.ModifyPlan(nil, &apps.OIDCAppModel{ClientSecret: tc.config}, &apps.OIDCAppModel{ClientSecret: tc.state})
			if !plan.ClientSecret.Equal(tc.expected) {
				t.Errorf("expected planned client_secret to be %s, got %s", tc.expected, plan.ClientSecret)
			}
		})
	}
}

func TestOIDCAppDefaultApplicationValidation(t *testing.T) {
	name, description := types.StringValue("OIDC default application"), types.StringValue("Default OIDC APP")
	testCases := []struct {
		name        string
		id          types.String
		appName     types.String
		description types.String
		disabled    types.Bool
		invalid     bool
	}{
		{"built-in values are valid", types.StringValue("descope-default-oidc"), name, description, types.BoolNull(), false},
		{"explicitly enabled is valid", types.StringValue("descope-default-oidc"), name, description, types.BoolValue(false), false},
		{"changed name is invalid", types.StringValue("descope-default-oidc"), types.StringValue("Renamed"), description, types.BoolNull(), true},
		{"omitted description is invalid", types.StringValue("descope-default-oidc"), name, types.StringNull(), types.BoolNull(), true},
		{"changed description is invalid", types.StringValue("descope-default-oidc"), name, types.StringValue("Custom"), types.BoolNull(), true},
		{"disabled is invalid", types.StringValue("descope-default-oidc"), name, description, types.BoolValue(true), true},
		{"unknown values are skipped", types.StringValue("descope-default-oidc"), types.StringUnknown(), types.StringUnknown(), types.BoolUnknown(), false},
		{"other apps are unrestricted", types.StringValue("my-app"), types.StringValue("Renamed"), types.StringNull(), types.BoolValue(true), false},
		{"unknown id is skipped", types.StringUnknown(), types.StringValue("Renamed"), types.StringNull(), types.BoolValue(true), false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			model := &apps.OIDCAppModel{ID: tc.id, Name: tc.appName, Description: tc.description, Disabled: tc.disabled}
			model.Validate(helpers.NewHandler(context.Background(), &diags))
			if diags.HasError() != tc.invalid {
				t.Errorf("expected invalid=%t, got %v", tc.invalid, diags)
			}
		})
	}
}

func TestOIDCAppClientIDPlan(t *testing.T) {
	testCases := []struct {
		name       string
		clientType types.String
		config     types.String
		state      types.String
		plan       types.String
		expected   types.String
	}{
		{"config id is kept", types.StringValue("confidential"), types.StringValue("pinned"), types.StringNull(), types.StringValue("pinned"), types.StringValue("pinned")},
		{"existing id is kept", types.StringValue("confidential"), types.StringNull(), types.StringValue("client-x"), types.StringValue("client-x"), types.StringValue("client-x")},
		{"switch to confidential expects a new id", types.StringValue("confidential"), types.StringNull(), types.StringValue(""), types.StringValue(""), types.StringUnknown()},
		{"switch to public expects a new id", types.StringValue("public"), types.StringNull(), types.StringValue(""), types.StringValue(""), types.StringUnknown()},
		{"unknown type expects a new id", types.StringUnknown(), types.StringNull(), types.StringValue(""), types.StringValue(""), types.StringUnknown()},
		{"legacy type has no id", types.StringValue(""), types.StringNull(), types.StringValue(""), types.StringValue(""), types.StringValue("")},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			plan := &apps.OIDCAppModel{ClientType: tc.clientType, ClientID: tc.plan}
			plan.ModifyPlan(nil, &apps.OIDCAppModel{ClientID: tc.config}, &apps.OIDCAppModel{ClientID: tc.state})
			if !plan.ClientID.Equal(tc.expected) {
				t.Errorf("expected planned client_id to be %s, got %s", tc.expected, plan.ClientID)
			}
		})
	}
}

func TestOIDCAppOmittedClientType(t *testing.T) {
	ctx := context.Background()
	attr, ok := apps.OIDCAppAttributes["client_type"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected client_type to be a string attribute")
	}
	t.Run("create leaves it to the server", func(t *testing.T) {
		if attr.Default != nil || !attr.Computed {
			t.Errorf("expected client_type to be computed with no default")
		}
	})
	t.Run("update keeps the stored value", func(t *testing.T) {
		raw := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
		req := planmodifier.StringRequest{State: tfsdk.State{Raw: raw}, Plan: tfsdk.Plan{Raw: raw}, StateValue: types.StringValue("confidential"), ConfigValue: types.StringNull(), PlanValue: types.StringUnknown()}
		for _, modifier := range attr.PlanModifiers {
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			modifier.PlanModifyString(ctx, req, resp)
			req.PlanValue = resp.PlanValue
		}
		if !req.PlanValue.Equal(types.StringValue("confidential")) {
			t.Errorf("expected the stored client type to be kept, got %s", req.PlanValue)
		}
	})
	t.Run("read without a type is legacy", func(t *testing.T) {
		objType, ok := apps.OIDCAppSchema.Type().TerraformType(ctx).(tftypes.Object)
		if !ok {
			t.Fatalf("expected the OIDC app schema to be an object")
		}
		values := map[string]tftypes.Value{}
		for name, typ := range objType.AttributeTypes {
			values[name] = tftypes.NewValue(typ, nil)
		}
		m := &apps.OIDCAppModel{}
		if diags := (tfsdk.State{Schema: apps.OIDCAppSchema, Raw: tftypes.NewValue(objType, values)}).Get(ctx, m); diags.HasError() {
			t.Fatalf("failed to build the OIDC app model: %v", diags)
		}
		m.SetValues(helpers.NewHandler(ctx, &diag.Diagnostics{}), map[string]any{"oidcSettings": map[string]any{}})
		if !m.ClientType.Equal(types.StringValue("")) {
			t.Errorf("expected an omitted client type to be read as legacy, got %s", m.ClientType)
		}
	})
}

func TestOIDCApp(t *testing.T) {
	projectID := testacc.ProjectID(t)
	a := testacc.OIDCApp(t)
	project := `project_id = "` + projectID + `"`

	var appID, clientSecret string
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
	// raw check since attribute checks treat empty as not set: older backends generate a secret on any create, newer only for confidential apps
	captureSecret := func(s *terraform.State) error {
		res, ok := s.RootModule().Resources[a.Path()]
		if !ok {
			return fmt.Errorf("resource %s not found in state", a.Path())
		}
		clientSecret = res.Primary.Attributes["client_secret"]
		return nil
	}
	confidentialSecret := func(s string) error {
		if s == "" {
			return fmt.Errorf("expected a client secret after the update to a confidential client type")
		}
		if clientSecret != "" && s != clientSecret {
			return fmt.Errorf("expected the client secret to be preserved in the state")
		}
		clientSecret = s
		return nil
	}

	createStep := resource.TestStep{
		Config: a.Config(project, `client_type = ""`, `deletion_protection = false`),
		Check: a.Check(map[string]any{
			"id":                                  captureID,
			"project_id":                          projectID,
			"name":                                a.Name,
			"description":                         "",
			"logo":                                "",
			"disabled":                            false,
			"login_page_url":                      testacc.AttributeIsSet,
			"claims":                              []string{},
			"force_authentication":                false,
			"backchannel_logout_url":              "",
			"logout_propagation":                  "",
			"notify_on_force_logout":              false,
			"custom_idp_initiated_login_page_url": "",
			"client_id":                           "",
			"client_type":                         "",
			"approved_redirect_urls":              []string{},
			"force_pkce":                          false,
			"default_audience":                    "",
			"trusted_apps_audience":               "",
		}, captureSecret),
	}

	a.Name += "-renamed"
	updateStep := resource.TestStep{
		Config: a.Config(project,
			`deletion_protection = false`,
			`description = "updated"`,
			`claims = ["sub", "email"]`,
			`client_type = "confidential"`,
			`approved_redirect_urls = ["https://sp.example.com/callback"]`,
			`default_audience = "empty"`,
			`trusted_apps_audience = "appId"`,
			`backchannel_logout_url = "https://example.com/logout"`,
			`logout_propagation = "none"`,
			`notify_on_force_logout = true`,
			`custom_idp_initiated_login_page_url = "https://sp.example.com/login"`,
			`force_pkce = true`,
			`refresh_token_disabled = true`,
		),
		Check: a.Check(map[string]any{
			"id":                                  sameID,
			"name":                                a.Name,
			"description":                         "updated",
			"claims":                              []string{"sub", "email"},
			"client_id":                           testacc.AttributeIsSet,
			"client_secret":                       confidentialSecret,
			"client_type":                         "confidential",
			"approved_redirect_urls":              []string{"https://sp.example.com/callback"},
			"default_audience":                    "empty",
			"trusted_apps_audience":               "appId",
			"backchannel_logout_url":              "https://example.com/logout",
			"logout_propagation":                  "none",
			"notify_on_force_logout":              true,
			"custom_idp_initiated_login_page_url": "https://sp.example.com/login",
			"force_pkce":                          true,
			"refresh_token_disabled":              true,
		}),
	}

	importStep := resource.TestStep{
		ResourceName:            a.Path(),
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateIdFunc:       testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
		ImportStateVerifyIgnore: []string{"deletion_protection"},
	}

	testacc.Run(t, createStep, updateStep, importStep)
}

func TestOIDCAppSettings(t *testing.T) {
	projectID := testacc.ProjectID(t)
	a := testacc.OIDCApp(t)
	j := testacc.JWTTemplate(t)
	project := `project_id = "` + projectID + `"`
	attribute := customAttributeName(a)
	template := j.Config(project, `type = "user"`, `template = jsonencode({ custom = "value" })`)

	createStep := resource.TestStep{
		PreConfig: defineCustomAttribute(t, projectID, attribute),
		Config: template + a.Config(project,
			`deletion_protection = false`,
			`client_type = "confidential"`,
			`dark_logo = "https://example.com/dark.png"`,
			`custom_attributes = jsonencode({ `+attribute+` = "one" })`,
			`force_dpop = true`,
			`no_scope_behavior = "grantDefaultScopes"`,
			`default_scopes = ["openid", "email"]`,
			`jwt_bearer_settings = {
				issuers = [{
					issuer = "https://issuer.example.com"
					jwks_uri = "https://example.com/jwks"
					sign_algorithm = "RS256"
					user_info_uri = "https://example.com/userinfo"
					external_id_field_name = "email"
				}]
				audience_to_use = "merged"
				scope_to_use = "original"
				custom_claims_to_use = "original"
			}`,
			`session_settings = {
				refresh_token_expiration = "3 weeks"
				session_token_expiration = "15 minutes"
				key_session_token_expiration = "2 hours"
				user_template_id = `+j.Path()+`.id
				key_template_id = `+j.Path()+`.id
			}`,
			`well_known_customization = {
				enabled = true
				hidden_fields = ["userinfo_endpoint"]
				removed_values = [{ field = "grant_types_supported", values = ["client_credentials"] }]
				scopes_supported = { extra = ["custom"], excluded = ["phone"] }
				claims_supported = { extra = ["custom"], excluded = ["phone"] }
			}`,
		),
		Check: a.Check(map[string]any{
			"dark_logo":                              "https://example.com/dark.png",
			"custom_attributes":                      `{"` + attribute + `":"one"}`,
			"created_time":                           testacc.AttributeMatchesPattern(`^[1-9][0-9]*$`),
			"issuer":                                 testacc.AttributeIsSet,
			"discovery_url":                          testacc.AttributeIsSet,
			"force_dpop":                             true,
			"no_scope_behavior":                      "grantDefaultScopes",
			"default_scopes":                         []string{"openid", "email"},
			"jwt_bearer_settings.issuers.#":          1,
			"jwt_bearer_settings.issuers.0.issuer":   "https://issuer.example.com",
			"jwt_bearer_settings.issuers.0.jwks_uri": "https://example.com/jwks",
			"jwt_bearer_settings.issuers.0.sign_algorithm":         "RS256",
			"jwt_bearer_settings.issuers.0.user_info_uri":          "https://example.com/userinfo",
			"jwt_bearer_settings.issuers.0.external_id_field_name": "email",
			"jwt_bearer_settings.audience_to_use":                  "merged",
			"jwt_bearer_settings.scope_to_use":                     "original",
			"jwt_bearer_settings.custom_claims_to_use":             "original",
			"session_settings.refresh_token_expiration":            "3 weeks",
			"session_settings.session_token_expiration":            "15 minutes",
			"session_settings.key_session_token_expiration":        "2 hours",
			"session_settings.user_template_id":                    testacc.AttributeIsSet,
			"session_settings.key_template_id":                     testacc.AttributeIsSet,
			"mtls_client_auth_methods":                             testacc.AttributeIsNotSet,
			"well_known_customization.enabled":                     true,
			"well_known_customization.hidden_fields":               []string{"userinfo_endpoint"},
			"well_known_customization.removed_values.0.field":      "grant_types_supported",
			"well_known_customization.scopes_supported.extra":      []string{"custom"},
			"well_known_customization.claims_supported.excluded":   []string{"phone"},
		}),
	}

	importStep := resource.TestStep{
		ResourceName:            a.Path(),
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateIdFunc:       testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
		ImportStateVerifyIgnore: []string{"deletion_protection"},
	}

	updateStep := resource.TestStep{
		Config: template + a.Config(project,
			`deletion_protection = false`,
			`client_type = "confidential"`,
			`custom_attributes = jsonencode({ `+attribute+` = "two" })`,
			`no_scope_behavior = "grantDefaultScopes"`,
			`default_scopes = ["profile"]`,
			`jwt_bearer_settings = {
				issuers = [
					{ issuer = "https://second.example.com", jwks_uri = "https://example.com/jwks2" },
					{ issuer = "https://issuer.example.com", jwks_uri = "https://example.com/jwks" },
				]
			}`,
			`session_settings = {
				refresh_token_expiration = "4 weeks"
				session_token_expiration = "20 minutes"
			}`,
			`well_known_customization = {
				hidden_fields = ["revocation_endpoint"]
			}`,
		),
		Check: a.Check(map[string]any{
			"dark_logo":                                     "",
			"custom_attributes":                             `{"` + attribute + `":"two"}`,
			"force_dpop":                                    false,
			"no_scope_behavior":                             "grantDefaultScopes",
			"default_scopes":                                []string{"profile"},
			"jwt_bearer_settings.issuers.#":                 2,
			"jwt_bearer_settings.issuers.0.issuer":          "https://second.example.com",
			"jwt_bearer_settings.issuers.1.jwks_uri":        "https://example.com/jwks",
			"jwt_bearer_settings.audience_to_use":           "request",
			"session_settings.refresh_token_expiration":     "4 weeks",
			"session_settings.key_session_token_expiration": "0 seconds",
			"session_settings.user_template_id":             "",
			"well_known_customization.enabled":              false,
			"well_known_customization.hidden_fields":        []string{"revocation_endpoint"},
			"well_known_customization.removed_values.#":     0,
		}),
	}

	resetStep := resource.TestStep{
		Config: a.Config(project, `deletion_protection = false`),
		Check: a.Check(map[string]any{
			"client_type":                              "confidential",
			"dark_logo":                                "",
			"custom_attributes":                        "{}",
			"force_dpop":                               false,
			"no_scope_behavior":                        "legacyNoScopePolicy",
			"default_scopes":                           []string{},
			"jwt_bearer_settings.issuers.#":            0,
			"jwt_bearer_settings.audience_to_use":      "request",
			"jwt_bearer_settings.custom_claims_to_use": "",
			"session_settings":                         testacc.AttributeIsNotSet,
			"well_known_customization.enabled":         false,
			"well_known_customization.hidden_fields":   []string{},
		}),
	}

	testacc.RunWithDestroyCheck(t, "descope_oidc_app", createStep, importStep, updateStep, resetStep)
}

func TestOIDCAppImportedClient(t *testing.T) {
	projectID := testacc.ProjectID(t)
	a := testacc.OIDCApp(t)
	project := `project_id = "` + projectID + `"`
	appID := "tf-oidc-" + a.Name[len(a.Name)-8:] // the app id attribute is limited to 30 characters

	createStep := resource.TestStep{
		Config: a.Config(project,
			`deletion_protection = false`,
			`id = "`+appID+`"`,
			`client_id = "client-`+appID+`"`,
			`client_secret = "secret-value-for-`+appID+`"`,
			`client_type = "confidential"`,
		),
		Check: a.Check(map[string]any{
			"id":            appID,
			"client_id":     "client-" + appID,
			"client_secret": "secret-value-for-" + appID,
		}),
	}

	testacc.Run(t, createStep)
}

func TestOIDCAppDeletionProtection(t *testing.T) {
	projectID := testacc.ProjectID(t)
	a := testacc.OIDCApp(t)
	project := `project_id = "` + projectID + `"`

	testacc.Run(t,
		resource.TestStep{
			Config: a.Config(project, `client_type = "confidential"`),
			Check: a.Check(map[string]any{
				"id":                  testacc.AttributeIsSet,
				"deletion_protection": testacc.AttributeIsNotSet,
			}),
		},
		resource.TestStep{
			Config:      a.Config(project, `client_type = "confidential"`),
			Destroy:     true,
			ExpectError: regexp.MustCompile(`Deletion Protection Enabled`),
		},
		resource.TestStep{
			Config: a.Config(project, `client_type = "confidential"`, `deletion_protection = false`),
		},
	)
}

func TestOIDCAppDefaultApplication(t *testing.T) {
	p := testacc.Project(t)
	adopted := `
		import {
			to = descope_oidc_app.default
			id = "${descope_project.test.id}/descope-default-oidc"
		}

		resource "descope_oidc_app" "default" {
			project_id = descope_project.test.id
			id = "descope-default-oidc"
			name = "OIDC default application"
			description = "Default OIDC APP"
			deletion_protection = false
		}
	`
	var projectID string
	testacc.Run(t,
		resource.TestStep{
			Config: p.Config(),
			Check: resource.TestCheckResourceAttrWith(p.Path(), "id", func(s string) error {
				projectID = s
				return nil
			}),
		},
		resource.TestStep{
			Config:      p.Config() + strings.Replace(adopted, `description = "Default OIDC APP"`, `description = "Custom"`, 1),
			ExpectError: regexp.MustCompile(`description of the built-in default OIDC application`),
		},
		resource.TestStep{
			Config: p.Config() + adopted,
			Check:  resource.TestCheckResourceAttr("descope_oidc_app.default", "id", "descope-default-oidc"),
		},
		resource.TestStep{
			Config: p.Config(),
			Check: func(*terraform.State) error {
				client := infra.NewClient("testacc", os.Getenv("DESCOPE_MANAGEMENT_KEY"), os.Getenv("DESCOPE_BASE_URL"))
				_, err := client.Get(context.Background(), projectID, "/v1/mgmt/sso/idp/app/load", map[string]string{"id": "descope-default-oidc"})
				return err
			},
		},
	)
}

func customAttributeName(app *testacc.Resource) string {
	return "tfattr" + app.Name[len(app.Name)-8:]
}

func defineCustomAttribute(t *testing.T, projectID, name string) func() {
	return func() {
		testacc.OutOfBandPost(t, projectID, "/v1/mgmt/apps/federated/customattributes/create", map[string]any{"attributes": []any{map[string]any{"name": name, "type": 1}}})
		t.Cleanup(func() {
			testacc.OutOfBandPost(t, projectID, "/v1/mgmt/apps/federated/customattributes/delete", map[string]any{"names": []string{name}})
		})
	}
}
