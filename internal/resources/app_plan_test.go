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

var appPlanTests = []struct {
	resource string
	schema   schema.Schema
	config   map[string]any
	urls     []string
}{
	{"descope_oidc_app", apps.OIDCAppSchema, map[string]any{"client_type": "public"}, []string{"issuer", "discovery_url"}},
	{"descope_saml_app", apps.SAMLAppSchema, map[string]any{}, []string{"idp_metadata_url", "idp_entity_id", "idp_sso_url"}},
	{"descope_wsfed_app", apps.WSFedAppSchema, map[string]any{}, []string{"idp_metadata_url", "idp_entity_id", "idp_sso_url", "idp_initiated_url", "idp_logout_url"}},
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
				config[name] = tftypes.NewValue(appType.AttributeTypes[name], v)
			}
			_, state := plan(tftypes.NewValue(appType, nil), object(config), object(config))
			for name, v := range state {
				if !v.IsKnown() {
					require.True(t, tc.schema.Attributes[name].IsComputed())
					state[name] = tftypes.NewValue(appType.AttributeTypes[name], nil)
					if appType.AttributeTypes[name].Is(tftypes.String) {
						state[name] = text("stored")
					} else if appType.AttributeTypes[name].Is(tftypes.Number) {
						state[name] = tftypes.NewValue(tftypes.Number, 1)
					}
				}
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
