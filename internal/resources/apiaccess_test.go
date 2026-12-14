package resources_test

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/models/settings"
	"github.com/descope/terraform-provider-descope/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

var apiAccessResources = map[string]schema.Schema{
	"descope_otp_settings":           settings.OTPSettingsSchema,
	"descope_magiclink_settings":     settings.MagicLinkSettingsSchema,
	"descope_enchantedlink_settings": settings.EnchantedLinkSettingsSchema,
	"descope_embeddedlink_settings":  settings.EmbeddedLinkSettingsSchema,
	"descope_oauth_settings":         settings.OAuthSettingsSchema,
	"descope_passkey_settings":       settings.PasskeySettingsSchema,
	"descope_password_settings":      settings.PasswordSettingsSchema,
	"descope_sso_settings":           settings.SSOSettingsSchema,
	"descope_totp_settings":          settings.TOTPSettingsSchema,
	"descope_notp_settings":          settings.NOTPSettingsSchema,
	"descope_push_settings":          settings.PushSettingsSchema,
}

const (
	apiAccessWarning   = "API Access Not Managed"
	deprecationWarning = "Attribute Deprecated"
)

func TestAPIAccessPlan(t *testing.T) {
	for typeName, sc := range apiAccessResources {
		t.Run(typeName, func(t *testing.T) {
			tests := []struct {
				name     string
				prior    map[string]any
				config   map[string]any
				planned  any
				disabled any
				warns    bool
			}{
				{"NewAttributeFalse", nil, map[string]any{"enable_api_access": false}, false, nil, false},
				{"NewAttributeTrue", nil, map[string]any{"enable_api_access": true}, true, nil, false},
				{"OldAttributeTrue", nil, map[string]any{"disabled": true}, false, true, false},
				{"OldAttributeFalse", nil, map[string]any{"disabled": false}, true, false, false},
				{"NeitherOnCreate", nil, map[string]any{}, tftypes.UnknownValue, nil, true},
				{"NeitherOnUpdate", map[string]any{"enable_api_access": true}, map[string]any{}, true, nil, true},
				{"NeitherOnUpdateOff", map[string]any{"enable_api_access": false}, map[string]any{}, false, nil, true},
				{"OldAttributeOnUpdate", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"disabled": false}, true, false, false},
				{"MigrateToNewAttribute", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"enable_api_access": false}, false, nil, false},
			}
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					planned, diags := planAPIAccess(t, typeName, sc, test.prior, test.config)
					require.Equal(t, test.planned, boolOrUnknown(t, planned["enable_api_access"]))
					require.Equal(t, test.disabled, boolOrUnknown(t, planned["disabled"]))
					require.Equal(t, test.warns, hasSummary(diags, apiAccessWarning))
				})
			}
		})
	}
}

func TestAPIAccessValidate(t *testing.T) {
	for typeName, sc := range apiAccessResources {
		t.Run(typeName, func(t *testing.T) {
			diags := validateAPIAccess(t, typeName, sc, map[string]any{"enable_api_access": true})
			require.Empty(t, diags)

			diags = validateAPIAccess(t, typeName, sc, map[string]any{})
			require.Empty(t, diags)

			diags = validateAPIAccess(t, typeName, sc, map[string]any{"disabled": true})
			require.Len(t, diags, 1)
			require.Equal(t, tfprotov6.DiagnosticSeverityWarning, diags[0].Severity)
			require.Equal(t, deprecationWarning, diags[0].Summary)
			require.Contains(t, diags[0].Detail, "enable_api_access")

			diags = validateAPIAccess(t, typeName, sc, map[string]any{"disabled": false, "enable_api_access": true})
			require.True(t, hasSeverity(diags, tfprotov6.DiagnosticSeverityError))
			require.Contains(t, errorDetails(diags), "disabled")
		})
	}
}

func TestAPIAccessUpgradeState(t *testing.T) {
	for typeName, sc := range apiAccessResources {
		t.Run(typeName, func(t *testing.T) {
			for _, raw := range []string{`{"id":"P1","project_id":"P1","disabled":false}`, `{"id":"P1","project_id":"P1","disabled":true}`} {
				ctx := context.Background()
				resp, err := newProtocolServer(t).UpgradeResourceState(ctx, &tfprotov6.UpgradeResourceStateRequest{
					TypeName: typeName,
					Version:  0,
					RawState: &tfprotov6.RawState{JSON: []byte(raw)},
				})
				require.NoError(t, err)
				require.Empty(t, resp.Diagnostics)
				value, err := resp.UpgradedState.Unmarshal(sc.Type().TerraformType(ctx))
				require.NoError(t, err)
				state := map[string]tftypes.Value{}
				require.NoError(t, value.As(&state))
				require.True(t, state["disabled"].IsNull())
				require.True(t, state["enable_api_access"].IsNull())
				require.Equal(t, "P1", stringValue(t, state["project_id"]))
			}
		})
	}
}

func newProtocolServer(t *testing.T) tfprotov6.ProviderServer {
	server, err := providerserver.NewProtocol6WithError(provider.NewDescopeProvider("test")())()
	require.NoError(t, err)
	return server
}

func apiAccessValue(t *testing.T, sc schema.Schema, values map[string]any) *tfprotov6.DynamicValue {
	objType, ok := sc.Type().TerraformType(context.Background()).(tftypes.Object)
	require.True(t, ok)
	attrs := map[string]tftypes.Value{}
	for name, attrType := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(attrType, values[name])
	}
	v, err := tfprotov6.NewDynamicValue(objType, tftypes.NewValue(objType, attrs))
	require.NoError(t, err)
	return &v
}

func planAPIAccess(t *testing.T, typeName string, sc schema.Schema, prior, config map[string]any) (map[string]tftypes.Value, []*tfprotov6.Diagnostic) {
	ctx := context.Background()
	objType := sc.Type().TerraformType(ctx)
	config = withProject(config, nil)
	priorState := tfprotov6.DynamicValue{}
	proposed := map[string]any{}
	if prior == nil {
		var err error
		priorState, err = tfprotov6.NewDynamicValue(objType, tftypes.NewValue(objType, nil))
		require.NoError(t, err)
	} else {
		prior = withProject(prior, "P1")
		priorState = *apiAccessValue(t, sc, prior)
		for name, value := range prior {
			proposed[name] = value
		}
		if _, ok := config["disabled"]; !ok {
			proposed["disabled"] = nil
		}
	}
	for name, value := range config {
		if value != nil {
			proposed[name] = value
		}
	}
	resp, err := newProtocolServer(t).PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         typeName,
		PriorState:       &priorState,
		ProposedNewState: apiAccessValue(t, sc, withProject(proposed, proposed["id"])),
		Config:           apiAccessValue(t, sc, config),
	})
	require.NoError(t, err)
	require.False(t, hasSeverity(resp.Diagnostics, tfprotov6.DiagnosticSeverityError), "%v", resp.Diagnostics)
	value, err := resp.PlannedState.Unmarshal(objType)
	require.NoError(t, err)
	planned := map[string]tftypes.Value{}
	require.NoError(t, value.As(&planned))
	return planned, resp.Diagnostics
}

func validateAPIAccess(t *testing.T, typeName string, sc schema.Schema, config map[string]any) []*tfprotov6.Diagnostic {
	resp, err := newProtocolServer(t).ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{
		TypeName: typeName,
		Config:   apiAccessValue(t, sc, withProject(config, nil)),
	})
	require.NoError(t, err)
	return resp.Diagnostics
}

func withProject(values map[string]any, id any) map[string]any {
	result := map[string]any{"project_id": "P1", "id": id}
	for name, value := range values {
		result[name] = value
	}
	return result
}

func boolOrUnknown(t *testing.T, value tftypes.Value) any {
	if !value.IsKnown() {
		return tftypes.UnknownValue
	}
	if value.IsNull() {
		return nil
	}
	var b bool
	require.NoError(t, value.As(&b))
	return b
}

func hasSummary(diags []*tfprotov6.Diagnostic, summary string) bool {
	for _, d := range diags {
		if d.Summary == summary {
			return true
		}
	}
	return false
}

func hasSeverity(diags []*tfprotov6.Diagnostic, severity tfprotov6.DiagnosticSeverity) bool {
	for _, d := range diags {
		if d.Severity == severity {
			return true
		}
	}
	return false
}

func errorDetails(diags []*tfprotov6.Diagnostic) string {
	details := ""
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			details += d.Detail
		}
	}
	return details
}
