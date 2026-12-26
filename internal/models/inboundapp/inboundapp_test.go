package inboundapp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/inboundapp"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestInboundAppClientTypeReplacement(t *testing.T) {
	testCases := []struct {
		name    string
		state   string
		plan    string
		replace bool
	}{
		{"legacy to confidential updates in place", "", "confidential", false},
		{"confidential to legacy replaces", "confidential", "", true},
		{"legacy to public replaces", "", "public", true},
		{"confidential to public replaces", "confidential", "public", true},
		{"public to confidential replaces", "public", "confidential", true},
		{"public to legacy replaces", "public", "", true},
		{"unchanged public is kept", "public", "public", false},
	}
	attr, ok := inboundapp.InboundAppAttributes["client_type"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected client_type to be a string attribute")
	}
	raw := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
	modifyPlan := func(state, config, planned types.String) (types.String, bool) {
		req := planmodifier.StringRequest{State: tfsdk.State{Raw: raw}, Plan: tfsdk.Plan{Raw: raw}, StateValue: state, ConfigValue: config, PlanValue: planned}
		replace := false
		for _, modifier := range attr.PlanModifiers {
			resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
			modifier.PlanModifyString(context.Background(), req, resp)
			req.PlanValue = resp.PlanValue
			replace = replace || resp.RequiresReplace
		}
		return req.PlanValue, replace
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := modifyPlan(types.StringValue(tc.state), types.StringValue(tc.plan), types.StringValue(tc.plan)); got != tc.replace {
				t.Errorf("expected requires replace to be %t, got %t", tc.replace, got)
			}
		})
	}
	t.Run("unknown config value replaces", func(t *testing.T) {
		if _, replace := modifyPlan(types.StringValue("confidential"), types.StringUnknown(), types.StringUnknown()); !replace {
			t.Errorf("expected requires replace when the planned client type is unknown")
		}
	})
	for name, state := range map[string]string{"legacy": "", "confidential": "confidential", "public": "public"} {
		t.Run("omitted value keeps "+name+" in place", func(t *testing.T) {
			planned, replace := modifyPlan(types.StringValue(state), types.StringNull(), types.StringUnknown())
			if replace || !planned.Equal(types.StringValue(state)) {
				t.Errorf("expected the stored client type %q to be kept in place, got %s with requires replace %t", state, planned, replace)
			}
		})
	}
	t.Run("omitted value on create is left to the server", func(t *testing.T) {
		if attr.Default != nil || !attr.Computed {
			t.Errorf("expected client_type to be computed with no default")
		}
	})
}

func TestInboundAppClientTypeValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	for _, value := range []tftypes.Value{tftypes.NewValue(tftypes.String, tftypes.UnknownValue), tftypes.NewValue(tftypes.String, nil)} {
		m := newInboundAppModel(t, value)
		if v, ok := m.Values(h)["clientType"]; ok {
			t.Errorf("expected a %s client type not to be sent, got %v", value, v)
		}
	}
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "public"))
	if v := m.Values(h)["clientType"]; v != "public" {
		t.Errorf("expected the client type to be sent as public, got %v", v)
	}
}

func TestInboundAppClientTypeSetValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	testCases := []struct {
		name     string
		data     map[string]any
		expected string
	}{
		{"server type is adopted", map[string]any{"clientType": "confidential"}, "confidential"},
		{"omitted server type is legacy", map[string]any{}, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, tftypes.UnknownValue))
			m.SetValues(h, tc.data)
			if !m.ClientType.Equal(types.StringValue(tc.expected)) {
				t.Errorf("expected client type %q, got %s", tc.expected, m.ClientType)
			}
		})
	}
}

func TestInboundAppGrantTypesModifyPlan(t *testing.T) {
	str := func(v any) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	enabled, disabled, unknown := types.BoolValue(false), types.BoolValue(true), types.BoolUnknown()
	testCases := []struct {
		name       string
		configType tftypes.Value
		planType   tftypes.Value
		update     bool
		configured types.Bool // client_credentials_disabled and jwt_bearer_disabled in the configuration
		proposed   types.Bool // the planned value of an omitted attribute: unknown on create, the stored value on update
		publicOnly types.Bool // the expected client_credentials_disabled and jwt_bearer_disabled
		other      types.Bool // the expected refresh_token_disabled, which is never configured here
		conflict   bool
	}{
		{"create public disables the public-only grants", str("public"), str("public"), false, types.BoolNull(), unknown, disabled, enabled, false},
		{"create public keeps the configured value", str("public"), str("public"), false, disabled, unknown, disabled, enabled, false},
		{"create confidential enables every grant", str("confidential"), str("confidential"), false, types.BoolNull(), unknown, enabled, enabled, false},
		{"create legacy enables every grant", str(""), str(""), false, types.BoolNull(), unknown, enabled, enabled, false},
		{"create with an omitted type is known after apply", str(nil), str(tftypes.UnknownValue), false, types.BoolNull(), unknown, unknown, enabled, false},
		{"create with an unknown type keeps the configured value", str(tftypes.UnknownValue), str(tftypes.UnknownValue), false, enabled, unknown, enabled, enabled, false},
		{"update keeps a stored value", str("confidential"), str("confidential"), true, types.BoolNull(), disabled, disabled, disabled, false},
		{"update keeps a configured value", str("confidential"), str("confidential"), true, enabled, disabled, enabled, disabled, false},
		{"update keeps a stored public client", str(nil), str("public"), true, types.BoolNull(), disabled, disabled, disabled, false},
		{"update rejects enabling a grant on a stored public client", str(nil), str("public"), true, enabled, disabled, enabled, disabled, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			config := newInboundAppModel(t, tc.configType)
			config.ClientCredentialsDisabled = tc.configured
			config.JWTBearerDisabled = tc.configured
			planned := tc.proposed
			if !tc.configured.IsNull() {
				planned = tc.configured
			}
			plan := newInboundAppModel(t, tc.planType)
			plan.ClientCredentialsDisabled = planned
			plan.JWTBearerDisabled = planned
			plan.RefreshTokenDisabled = tc.proposed
			state := newInboundAppModel(t, str(nil))
			if tc.update {
				state.ID = types.StringValue("TPA1")
			}
			diags := diag.Diagnostics{}
			plan.ModifyPlan(helpers.NewHandler(context.Background(), &diags), config, state)
			if diags.HasError() != tc.conflict {
				t.Errorf("expected a conflict to be %t, got %v", tc.conflict, diags)
			}
			if !plan.ClientCredentialsDisabled.Equal(tc.publicOnly) || !plan.JWTBearerDisabled.Equal(tc.publicOnly) {
				t.Errorf("expected client_credentials_disabled and jwt_bearer_disabled to be planned as %s, got %s and %s", tc.publicOnly, plan.ClientCredentialsDisabled, plan.JWTBearerDisabled)
			}
			if !plan.RefreshTokenDisabled.Equal(tc.other) {
				t.Errorf("expected refresh_token_disabled to be planned as %s, got %s", tc.other, plan.RefreshTokenDisabled)
			}
		})
	}
	// An omitted attribute must keep the stored value, and a static default would also plan a change for a public client
	for _, name := range []string{"authorization_code_disabled", "client_credentials_disabled", "refresh_token_disabled", "jwt_bearer_disabled", "device_code_disabled", "token_exchange_disabled"} {
		t.Run(name+" has no static default", func(t *testing.T) {
			attr, ok := inboundapp.InboundAppAttributes[name].(schema.BoolAttribute)
			if !ok || attr.Default != nil || !attr.Computed {
				t.Errorf("expected %s to be computed with no default", name)
			}
		})
	}
}

func TestInboundAppGrantTypesValidate(t *testing.T) {
	testCases := []struct {
		name       string
		clientType string
		configured types.Bool
		conflict   bool
	}{
		{"public cannot enable the grant", "public", types.BoolValue(false), true},
		{"public can disable the grant", "public", types.BoolValue(true), false},
		{"public can omit the grant", "public", types.BoolNull(), false},
		{"public allows an unknown value", "public", types.BoolUnknown(), false},
		{"confidential can enable the grant", "confidential", types.BoolValue(false), false},
	}
	for _, tc := range testCases {
		for _, field := range []string{"client_credentials_disabled", "jwt_bearer_disabled"} {
			t.Run(tc.name+" "+field, func(t *testing.T) {
				m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, tc.clientType))
				if field == "client_credentials_disabled" {
					m.ClientCredentialsDisabled = tc.configured
				} else {
					m.JWTBearerDisabled = tc.configured
				}
				diags := diag.Diagnostics{}
				m.Validate(helpers.NewHandler(context.Background(), &diags))
				if diags.HasError() != tc.conflict {
					t.Errorf("expected a conflict to be %t, got %v", tc.conflict, diags)
				}
			})
		}
	}
}

func TestInboundAppGrantTypesValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	keys := []string{"authorizationCodeDisabled", "clientCredentialsDisabled", "refreshTokenDisabled", "jwtBearerDisabled", "deviceCodeDisabled", "tokenExchangeDisabled"}
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	data := map[string]any{}
	for _, key := range keys {
		data[key] = true
	}
	m.SetValues(h, data)
	values := m.Values(h)
	for _, key := range keys {
		if values[key] != true {
			t.Errorf("expected %s to round trip as true, got %v", key, values[key])
		}
	}
}

func TestInboundAppCustomAttributesValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	m.CustomAttributes = types.StringValue(`{"managingOrganization": "org-1", "tier": 2}`)
	expected := map[string]any{"managingOrganization": "org-1", "tier": json.Number("2")}
	if values := m.Values(h)["customAttributes"]; !reflect.DeepEqual(values, expected) {
		t.Errorf("expected custom attributes to be sent as %v, got %v", expected, values)
	}

	m.SetValues(h, map[string]any{"customAttributes": map[string]any{"tier": float64(2), "managingOrganization": "org-1"}})
	if m.CustomAttributes.ValueString() != `{"managingOrganization": "org-1", "tier": 2}` {
		t.Errorf("expected an equivalent server document to keep the configured formatting, got %s", m.CustomAttributes)
	}

	m.SetValues(h, map[string]any{"customAttributes": map[string]any{}})
	if m.CustomAttributes.ValueString() != "{}" {
		t.Errorf("expected values cleared outside Terraform to be read back as an empty object, got %s", m.CustomAttributes)
	}

	m.CustomAttributes = types.StringValue(`{"managingOrganization": "org-1"}`)
	m.SetValues(h, map[string]any{})
	if m.CustomAttributes.ValueString() != "{}" {
		t.Errorf("expected custom attributes omitted by the server to be read back as an empty object, got %s", m.CustomAttributes)
	}
}

func TestInboundAppTagsValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	m.SetValues(h, map[string]any{"tags": []any{"our-agent"}})
	if tags := fmt.Sprint(m.Values(h)["tags"]); tags != "[our-agent]" {
		t.Errorf("expected tags to round trip as [our-agent], got %s", tags)
	}
}

// The backend limits a tag to 100 bytes, and LengthBetween counts bytes, so a tag of
// 51 two-byte characters fails at plan time instead of at apply.
func TestInboundAppTagsLengthInBytes(t *testing.T) {
	attr, ok := inboundapp.InboundAppAttributes["tags"].(schema.SetAttribute)
	if !ok {
		t.Fatalf("expected tags to be a set attribute")
	}
	ctx := context.Background()
	for value, wantErr := range map[string]bool{
		strings.Repeat("a", 100):     false,
		strings.Repeat("\u05d0", 50): false, // 100 bytes
		strings.Repeat("\u05d0", 51): true,  // 102 bytes
	} {
		set, diags := types.SetValueFrom(ctx, types.StringType, []string{value})
		if diags.HasError() {
			t.Fatalf("failed to build set: %v", diags)
		}
		resp := &validator.SetResponse{}
		for _, v := range attr.Validators {
			v.ValidateSet(ctx, validator.SetRequest{Path: path.Root("tags"), ConfigValue: set}, resp)
		}
		if resp.Diagnostics.HasError() != wantErr {
			t.Errorf("tag of %d bytes: expected error %v, got %v", len(value), wantErr, resp.Diagnostics)
		}
	}
}

func newInboundAppModel(t *testing.T, clientType tftypes.Value) *inboundapp.InboundAppModel {
	ctx := context.Background()
	objType, ok := inboundapp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("expected the inbound app schema to be an object")
	}
	values := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	values["client_type"] = clientType
	values["custom_attributes"] = tftypes.NewValue(tftypes.String, "{}")
	m := &inboundapp.InboundAppModel{}
	if diags := (tfsdk.Plan{Schema: inboundapp.Schema, Raw: tftypes.NewValue(objType, values)}).Get(ctx, m); diags.HasError() {
		t.Fatalf("failed to build the inbound app model: %v", diags)
	}
	return m
}

func TestInboundAppDeletionProtection(t *testing.T) {
	p := testacc.Project(t)
	a := testacc.InboundApp(t)
	testacc.Run(t,
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
			`),
			Check: a.Check(map[string]any{
				"deletion_protection": testacc.AttributeIsNotSet,
			}),
		},
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
			`),
			Destroy:     true,
			ExpectError: regexp.MustCompile(`Deletion Protection Enabled`),
		},
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "public"
			`),
			ExpectError: regexp.MustCompile(`Deletion Protection Enabled`),
		},
		// The flag change must be applied on its own before the replacement is allowed
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
		},
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				deletion_protection = false
				client_type = "public"
			`),
			Check: a.Check(map[string]any{
				"client_type":         "public",
				"deletion_protection": "false",
			}),
		},
	)
}

func TestInboundApp(t *testing.T) {
	p := testacc.Project(t)
	a := testacc.InboundApp(t)
	j := testacc.JWTTemplate(t)
	j2 := testacc.JWTTemplate(t)
	j2.ID = "other"
	testacc.Run(t,
		// Test basic creation with the required fields and a client type
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
			`),
			Check: a.Check(map[string]any{
				"id":                               testacc.AttributeIsSet,
				"project_id":                       testacc.AttributeIsSet,
				"name":                             a.Name,
				"description":                      "",
				"client_type":                      "confidential",
				"client_id":                        testacc.AttributeIsSet,
				"client_secret":                    testacc.AttributeIsSet,
				"force_pkce":                       "false",
				"approved_callback_urls.#":         "0",
				"permissions_scopes.#":             "0",
				"attributes_scopes.#":              "0",
				"connections_scopes.#":             "0",
				"audience_whitelist.#":             "0",
				"force_add_all_authorization_info": "false",
				"force_dpop":                       "false",
				"default_audience":                 "",
				"tags.#":                           "0",
			}),
		},
		// Test update with description and callback URLs
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				description = "Updated description"
				force_pkce = true
				approved_callback_urls = ["https://example.com/callback"]
				tags = ["our-agent"]
				permissions_scopes = [
					{
						name = "openid"
						description = "Foo"
					},
					{
						name = "email"
						description = "Access email"
						optional = true
					},
				]
			`),
			Check: a.Check(map[string]any{
				"description":                      "Updated description",
				"force_pkce":                       "true",
				"approved_callback_urls.#":         "1",
				"approved_callback_urls.0":         "https://example.com/callback",
				"permissions_scopes.#":             "2",
				"permissions_scopes.0.name":        "openid",
				"permissions_scopes.1.name":        "email",
				"permissions_scopes.1.description": "Access email",
				"permissions_scopes.1.optional":    "true",
				"tags.#":                           "1",
				"tags.0":                           "our-agent",
			}),
		},
		// Test update with session settings
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				session_settings = {
					enabled = true
					refresh_token_expiration = "4 weeks"
					session_token_expiration = "10 minutes"
					key_session_token_expiration = "30 minutes"
				}
			`),
			Check: a.Check(map[string]any{
				"session_settings.enabled":                      "true",
				"session_settings.refresh_token_expiration":     "4 weeks",
				"session_settings.session_token_expiration":     "10 minutes",
				"session_settings.key_session_token_expiration": "30 minutes",
			}),
		},
		// Test session settings with refresh token inactivity
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				session_settings = {
					enabled = true
					enable_inactivity = true
					inactivity_time = "30 days"
				}
			`),
			Check: a.Check(map[string]any{
				"session_settings.enabled":           "true",
				"session_settings.enable_inactivity": "true",
				"session_settings.inactivity_time":   "30 days",
			}),
		},
		// Import reads the stored inactivity settings back
		resource.TestStep{
			ResourceName:      a.Path(),
			ImportState:       true,
			ImportStateIdFunc: testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				if len(states) != 1 {
					return fmt.Errorf("expected one imported inbound app, got %d", len(states))
				}
				if v := states[0].Attributes["session_settings.enable_inactivity"]; v != "true" {
					return fmt.Errorf("expected the imported enable_inactivity to be true, got %q", v)
				}
				if v := states[0].Attributes["session_settings.inactivity_time"]; v != "30 days" {
					return fmt.Errorf("expected the imported inactivity_time to be 30 days, got %q", v)
				}
				return nil
			},
		},
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				session_settings = {
					enabled = true
					enable_inactivity = true
					inactivity_time = "5 minutes"
				}
			`),
			ExpectError: regexp.MustCompile(`Invalid Attribute Value`),
		},
		// Test session settings with a user JWT template
		resource.TestStep{
			Config: p.Config() + j.Config(`
				project_id = `+p.Path()+`.id
				type = "user"
				template = "{}"
			`) + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				session_settings = {
					enabled = true
					refresh_token_expiration = "4 weeks"
					session_token_expiration = "10 minutes"
					key_session_token_expiration = "30 minutes"
					user_template_id = `+j.Path()+`.id
				}
			`),
			Check: a.Check(map[string]any{
				"session_settings.enabled":                      "true",
				"session_settings.refresh_token_expiration":     "4 weeks",
				"session_settings.session_token_expiration":     "10 minutes",
				"session_settings.key_session_token_expiration": "30 minutes",
				"session_settings.user_template_id":             testacc.AttributeHasPrefix("JT"),
				"session_settings.enable_inactivity":            "false",
				"session_settings.inactivity_time":              "12 minutes",
			}),
		},
		resource.TestStep{
			Config: p.Config() + j2.Config(`
				project_id = `+p.Path()+`.id
				type = "user"
				template = "{}"
			`) + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				session_settings = {
					enabled = true
					refresh_token_expiration = "4 weeks"
					session_token_expiration = "10 minutes"
					key_session_token_expiration = "30 minutes"
					user_template_id = `+j2.Path()+`.id
				}
			`),
			Check: a.Check(map[string]any{
				"session_settings.enabled":                      "true",
				"session_settings.refresh_token_expiration":     "4 weeks",
				"session_settings.session_token_expiration":     "10 minutes",
				"session_settings.key_session_token_expiration": "30 minutes",
				"session_settings.user_template_id":             testacc.AttributeHasPrefix("JT"),
			}),
		},
		// Test import with composite ID
		resource.TestStep{
			ResourceName:      a.Path(),
			ImportState:       true,
			ImportStateIdFunc: testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
		},
		// Disable the default deletion protection so the resource can be destroyed
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
		},
		// force_dpop needs an explicit client type
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				deletion_protection = false
				client_type = "confidential"
				force_dpop = true
			`),
			Check: a.Check(map[string]any{
				"client_type": "confidential",
				"force_dpop":  "true",
			}),
		},
		// Destroy resource
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
			Destroy: true,
		},
	)
}

func TestInboundAppGrantTypes(t *testing.T) {
	p := testacc.Project(t)
	a := testacc.InboundApp(t)
	pub := testacc.InboundApp(t)
	pub.ID = "public"
	testacc.Run(t,
		// Every grant type is enabled by default
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
			Check: a.Check(map[string]any{
				"authorization_code_disabled": "false",
				"client_credentials_disabled": "false",
				"refresh_token_disabled":      "false",
				"jwt_bearer_disabled":         "false",
				"device_code_disabled":        "false",
				"token_exchange_disabled":     "false",
			}),
		},
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
				authorization_code_disabled = true
				client_credentials_disabled = true
				refresh_token_disabled = true
				jwt_bearer_disabled = true
				device_code_disabled = true
				token_exchange_disabled = true
			`),
			Check: a.Check(map[string]any{
				"authorization_code_disabled": "true",
				"client_credentials_disabled": "true",
				"refresh_token_disabled":      "true",
				"jwt_bearer_disabled":         "true",
				"device_code_disabled":        "true",
				"token_exchange_disabled":     "true",
			}),
		},
		// Import reads the stored grant types back
		resource.TestStep{
			ResourceName:      a.Path(),
			ImportState:       true,
			ImportStateIdFunc: testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				if len(states) != 1 {
					return fmt.Errorf("expected one imported inbound app, got %d", len(states))
				}
				for _, attr := range []string{"authorization_code_disabled", "client_credentials_disabled", "refresh_token_disabled", "jwt_bearer_disabled", "device_code_disabled", "token_exchange_disabled"} {
					if v := states[0].Attributes[attr]; v != "true" {
						return fmt.Errorf("expected the imported %s to be true, got %q", attr, v)
					}
				}
				return nil
			},
		},
		// Removing the attributes keeps the stored grant types
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
			},
			Check: a.Check(map[string]any{
				"authorization_code_disabled": "true",
				"client_credentials_disabled": "true",
				"refresh_token_disabled":      "true",
				"jwt_bearer_disabled":         "true",
				"device_code_disabled":        "true",
				"token_exchange_disabled":     "true",
			}),
		},
		// Setting them to false enables the grant types again
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
				authorization_code_disabled = false
				client_credentials_disabled = false
				refresh_token_disabled = false
				jwt_bearer_disabled = false
				device_code_disabled = false
				token_exchange_disabled = false
			`),
			Check: a.Check(map[string]any{
				"authorization_code_disabled": "false",
				"client_credentials_disabled": "false",
				"refresh_token_disabled":      "false",
				"jwt_bearer_disabled":         "false",
				"device_code_disabled":        "false",
				"token_exchange_disabled":     "false",
			}),
		},
		// A public client cannot use the client_credentials or jwt-bearer grant types
		resource.TestStep{
			Config: p.Config() + pub.Config(`
				project_id = `+p.Path()+`.id
				client_type = "public"
				deletion_protection = false
				client_credentials_disabled = false
			`),
			ExpectError: regexp.MustCompile(`client_credentials_disabled field cannot be false`),
		},
		resource.TestStep{
			Config: p.Config() + pub.Config(`
				project_id = `+p.Path()+`.id
				client_type = "public"
				deletion_protection = false
			`),
			Check: pub.Check(map[string]any{
				"client_credentials_disabled": "true",
				"jwt_bearer_disabled":         "true",
				"refresh_token_disabled":      "false",
			}),
		},
		// A public client is updated in place with its grant types
		resource.TestStep{
			Config: p.Config() + pub.Config(`
				project_id = `+p.Path()+`.id
				client_type = "public"
				deletion_protection = false
				description = "Public client"
				refresh_token_disabled = true
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(pub.Path(), plancheck.ResourceActionUpdate)},
			},
			Check: pub.Check(map[string]any{
				"description":                 "Public client",
				"client_credentials_disabled": "true",
				"jwt_bearer_disabled":         "true",
				"refresh_token_disabled":      "true",
			}),
		},
		// The stored public client type still rejects the grant types when client_type is removed from the configuration
		resource.TestStep{
			Config: p.Config() + pub.Config(`
				project_id = `+p.Path()+`.id
				deletion_protection = false
				description = "Public client"
				refresh_token_disabled = true
				jwt_bearer_disabled = false
			`),
			ExpectError: regexp.MustCompile(`jwt_bearer_disabled field cannot be false`),
		},
	)
}

func TestInboundAppCustomAttributes(t *testing.T) {
	p := testacc.Project(t)
	a := testacc.InboundApp(t)
	attr := testacc.InboundAppAttribute(t)
	attrConfig := attr.Block(`
		project_id = ` + p.Path() + `.id
		id = "managingOrg"
		name = "Managing Organization"
		type = "string"
	`)
	testacc.Run(t,
		// An app is created with no custom attribute values by default
		resource.TestStep{
			Config: p.Config() + attrConfig + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
			Check: a.Check(map[string]any{
				"custom_attributes": "{}",
			}),
		},
		// The value references the attribute definition so it is applied after it
		resource.TestStep{
			Config: p.Config() + attrConfig + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
				custom_attributes = jsonencode({ (`+attr.Path()+`.id) = "org-1" })
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(a.Path(), plancheck.ResourceActionUpdate)},
			},
			Check: a.Check(map[string]any{
				"custom_attributes": testacc.AttributeMatchesJSON(`{"managingOrg":"org-1"}`),
			}),
		},
		resource.TestStep{
			Config: p.Config() + attrConfig + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
				custom_attributes = jsonencode({ (`+attr.Path()+`.id) = "org-2" })
			`),
			Check: a.Check(map[string]any{
				"custom_attributes": testacc.AttributeMatchesJSON(`{"managingOrg":"org-2"}`),
			}),
		},
		// Import reads the stored values back
		resource.TestStep{
			ResourceName:      a.Path(),
			ImportState:       true,
			ImportStateIdFunc: testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				if len(states) != 1 {
					return fmt.Errorf("expected one imported inbound app, got %d", len(states))
				}
				return testacc.AttributeMatchesJSON(`{"managingOrg":"org-2"}`)(states[0].Attributes["custom_attributes"])
			},
		},
		// Removing the attribute from the configuration clears the values
		resource.TestStep{
			Config: p.Config() + attrConfig + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
			Check: a.Check(map[string]any{
				"custom_attributes": "{}",
			}),
		},
	)
}

func TestInboundAppLegacyClientType(t *testing.T) {
	p := testacc.Project(t)
	a := testacc.InboundApp(t)

	var clientID, clientSecret string
	captureClientID := func(s string) error {
		clientID = s
		return nil
	}
	captureClientSecret := func(s string) error {
		if s == "" {
			return fmt.Errorf("expected a client secret for a legacy app")
		}
		clientSecret = s
		return nil
	}
	sameClientID := func(s string) error {
		if s != clientID {
			return fmt.Errorf("expected client_id to be preserved as %s, got %s", clientID, s)
		}
		return nil
	}
	sameClientSecret := func(s string) error {
		if s != clientSecret {
			return fmt.Errorf("expected client_secret to be preserved")
		}
		return nil
	}

	testacc.Run(t,
		// A legacy app is created with a client ID and secret
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = ""
				deletion_protection = false
			`),
			Check: a.Check(map[string]any{
				"client_type":   "",
				"client_id":     captureClientID,
				"client_secret": captureClientSecret,
			}),
		},
		// Moving from the legacy type to confidential updates the app in place and keeps its credentials
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = "confidential"
				deletion_protection = false
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(a.Path(), plancheck.ResourceActionUpdate)},
			},
			Check: a.Check(map[string]any{
				"client_type":   "confidential",
				"client_id":     sameClientID,
				"client_secret": sameClientSecret,
			}),
		},
		// Removing client_type from the configuration keeps the stored type
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				deletion_protection = false
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
			},
			Check: a.Check(map[string]any{
				"client_type": "confidential",
			}),
		},
		// Moving back to the legacy type replaces the app
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				client_type = ""
				deletion_protection = false
			`),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(a.Path(), plancheck.ResourceActionReplace)},
			},
			Check: a.Check(map[string]any{
				"client_type": "",
			}),
		},
	)
}
