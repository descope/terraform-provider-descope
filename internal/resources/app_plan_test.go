package resources_test

import (
	"context"
	"maps"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/models/apps"
	"github.com/descope/terraform-provider-descope/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

var oidcAppPlanConfig = map[string]any{
	"client_type":              "public",
	"jwt_bearer_settings":      map[string]any{"issuers": []any{map[string]any{"issuer": "https://issuer.example.com"}}},
	"mtls_client_auth_methods": map[string]any{"self_signed_tls_client_auth": []any{map[string]any{"name": "cert", "pem": "pem"}}},
}

var appPlanTests = []struct {
	resource string
	schema   schema.Schema
	config   map[string]any
	urls     []string
}{
	{"descope_oidc_app", apps.OIDCAppSchema, oidcAppPlanConfig, []string{"issuer", "discovery_url"}},
	{"descope_saml_app", apps.SAMLAppSchema, map[string]any{}, []string{"idp_metadata_url", "idp_entity_id", "idp_sso_url"}},
	{"descope_wsfed_app", apps.WSFedAppSchema, map[string]any{}, []string{"idp_metadata_url", "idp_entity_id", "idp_sso_url", "idp_initiated_url", "idp_logout_url"}},
}

func appPlanValue(typ tftypes.Type, v any) tftypes.Value {
	switch v := v.(type) {
	case map[string]any:
		objectType, _ := typ.(tftypes.Object)
		attrs := map[string]tftypes.Value{}
		for name, attrType := range objectType.AttributeTypes {
			attrs[name] = appPlanValue(attrType, v[name])
		}
		return tftypes.NewValue(typ, attrs)
	case []any:
		listType, _ := typ.(tftypes.List)
		elems := []tftypes.Value{}
		for _, elem := range v {
			elems = append(elems, appPlanValue(listType.ElementType, elem))
		}
		return tftypes.NewValue(typ, elems)
	default:
		return tftypes.NewValue(typ, v)
	}
}

func TestAppURLsPlan(t *testing.T) {
	ctx := context.Background()
	for _, tc := range appPlanTests {
		t.Run(tc.resource, func(t *testing.T) {
			server, err := providerserver.NewProtocol6WithError(provider.NewDescopeProvider("test")())()
			require.NoError(t, err)
			appType, ok := tc.schema.Type().TerraformType(ctx).(tftypes.Object)
			require.True(t, ok)
			encode := func(v tftypes.Value) *tfprotov6.DynamicValue {
				dv, err := tfprotov6.NewDynamicValue(appType, v)
				require.NoError(t, err)
				return &dv
			}
			object := func(values map[string]tftypes.Value) tftypes.Value {
				attrs := map[string]tftypes.Value{}
				for name, typ := range appType.AttributeTypes {
					attrs[name] = tftypes.NewValue(typ, nil)
				}
				maps.Copy(attrs, values)
				return tftypes.NewValue(appType, attrs)
			}
			plan := func(prior, proposed, config tftypes.Value) (tftypes.Value, map[string]tftypes.Value) {
				resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: tc.resource, PriorState: encode(prior), ProposedNewState: encode(proposed), Config: encode(config)})
				require.NoError(t, err)
				for _, d := range resp.Diagnostics {
					require.NotEqual(t, tfprotov6.DiagnosticSeverityError, d.Severity, d.Detail)
				}
				planned, err := resp.PlannedState.Unmarshal(appType)
				require.NoError(t, err)
				attrs := map[string]tftypes.Value{}
				require.NoError(t, planned.As(&attrs))
				return planned, attrs
			}
			text := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }

			config := map[string]tftypes.Value{"project_id": text("P1"), "name": text("app"), "custom_attributes": text(`{"a":1}`)}
			for name, v := range tc.config {
				config[name] = appPlanValue(appType.AttributeTypes[name], v)
			}
			_, state := plan(tftypes.NewValue(appType, nil), object(config), object(config))
			for name, v := range state {
				if !v.IsKnown() {
					require.True(t, tc.schema.Attributes[name].IsComputed())
				}
				state[name], err = tftypes.Transform(v, func(_ *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
					if v.IsKnown() {
						return v, nil
					} else if v.Type().Is(tftypes.String) {
						return text("stored"), nil
					} else if v.Type().Is(tftypes.Number) {
						return tftypes.NewValue(tftypes.Number, 1), nil
					}
					return tftypes.NewValue(v.Type(), nil), nil
				})
				require.NoError(t, err)
			}

			update := func(name, value string) (tftypes.Value, map[string]tftypes.Value) {
				changed, proposed := maps.Clone(config), maps.Clone(state)
				changed[name], proposed[name] = text(value), text(value)
				return plan(object(state), object(proposed), object(changed))
			}
			_, renamed := update("name", "renamed")
			for _, name := range tc.urls {
				require.False(t, renamed[name].IsKnown(), name)
			}
			require.True(t, renamed["id"].IsKnown())

			reformatted, _ := update("custom_attributes", `{ "a": 1 }`)
			require.True(t, reformatted.Equal(object(state)), "expected no changes, got %s", reformatted)

			if tc.resource != "descope_oidc_app" {
				return
			}
			unknownURI := maps.Clone(config)
			unknownURI["jwt_bearer_settings"], err = tftypes.Transform(config["jwt_bearer_settings"], func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
				if p.LastStep() == tftypes.AttributeName("jwks_uri") {
					return tftypes.NewValue(tftypes.String, tftypes.UnknownValue), nil
				}
				return v, nil
			})
			require.NoError(t, err)
			proposed := maps.Clone(state)
			proposed["jwt_bearer_settings"] = unknownURI["jwt_bearer_settings"]
			_, planned := plan(object(state), object(proposed), object(unknownURI))
			require.False(t, planned["jwt_bearer_settings"].IsFullyKnown())
			require.False(t, planned["issuer"].IsKnown())
		})
	}
}

func TestAppEmptyCustomAttributes(t *testing.T) {
	ctx := context.Background()
	for _, tc := range appPlanTests {
		t.Run(tc.resource, func(t *testing.T) {
			attribute, ok := tc.schema.Attributes["custom_attributes"].(schema.StringAttribute)
			require.True(t, ok)
			for value, invalid := range map[string]bool{"": true, "x": true, "{}": false} {
				resp := &validator.StringResponse{}
				for _, v := range attribute.Validators {
					v.ValidateString(ctx, validator.StringRequest{Path: path.Root("custom_attributes"), ConfigValue: types.StringValue(value)}, resp)
				}
				require.Equal(t, invalid, resp.Diagnostics.HasError(), value)
			}
		})
	}
}
