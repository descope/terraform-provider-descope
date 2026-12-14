package resources_test

import (
	"context"
	"fmt"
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
				{"NewAttributeFalse", nil, map[string]any{"enable_api_access": false}, false, true, false},
				{"NewAttributeTrue", nil, map[string]any{"enable_api_access": true}, true, false, false},
				{"OldAttributeTrue", nil, map[string]any{"disabled": true}, false, true, false},
				{"OldAttributeFalse", nil, map[string]any{"disabled": false}, true, false, false},
				{"NeitherOnCreate", nil, map[string]any{}, tftypes.UnknownValue, tftypes.UnknownValue, true},
				{"NeitherOnUpdate", map[string]any{"enable_api_access": true, "disabled": false}, map[string]any{}, true, false, true},
				{"NeitherOnUpdateOff", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{}, false, true, true},
				{"OldAttributeOnUpdate", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"disabled": false}, true, false, false},
				{"NewAttributeOnUpdate", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"enable_api_access": true}, true, false, false},
				{"MigrateToNewAttribute", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"enable_api_access": false}, false, true, false},
				{"MigrateToOldAttribute", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"disabled": true}, false, true, false},
				{"NewAttributeUnknown", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"enable_api_access": tftypes.UnknownValue}, tftypes.UnknownValue, tftypes.UnknownValue, false},
				{"OldAttributeUnknown", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"disabled": tftypes.UnknownValue}, tftypes.UnknownValue, tftypes.UnknownValue, false},
				{"NewAttributeSetOldUnknown", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"enable_api_access": true, "disabled": tftypes.UnknownValue}, true, tftypes.UnknownValue, false},
				{"OldAttributeSetNewUnknown", map[string]any{"enable_api_access": false, "disabled": true}, map[string]any{"enable_api_access": tftypes.UnknownValue, "disabled": true}, tftypes.UnknownValue, true, false},
			}
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					planned, diags := planAPIAccess(t, typeName, sc, test.prior, test.config)
					require.Empty(t, errorDetails(diags))
					require.Equal(t, test.planned, boolOrUnknown(t, planned["enable_api_access"]))
					require.Equal(t, test.disabled, boolOrUnknown(t, planned["disabled"]))
					require.Equal(t, test.warns, hasSummary(diags, apiAccessWarning))
				})
			}
		})
	}
}

func TestAPIAccessPlanWithoutRefresh(t *testing.T) {
	for typeName, sc := range apiAccessResources {
		t.Run(typeName, func(t *testing.T) {
			planned, diags := planAPIAccess(t, typeName, sc, map[string]any{"disabled": false}, map[string]any{})
			require.Empty(t, errorDetails(diags))
			require.Contains(t, []any{false, tftypes.UnknownValue}, boolOrUnknown(t, planned["disabled"]))
		})
	}
}

func TestAPIAccessPlanIgnoreChanges(t *testing.T) {
	for typeName, sc := range apiAccessResources {
		t.Run(typeName, func(t *testing.T) {
			for _, value := range []bool{true, false} {
				prior := map[string]any{"enable_api_access": value, "disabled": !value}

				_, diags := planAPIAccess(t, typeName, sc, prior, map[string]any{"enable_api_access": value, "disabled": value})
				require.Contains(t, errorDetails(diags), "ignore_changes")

				planned, diags := planAPIAccess(t, typeName, sc, prior, map[string]any{"enable_api_access": value, "disabled": !value})
				require.Empty(t, errorDetails(diags))
				require.Equal(t, value, boolOrUnknown(t, planned["enable_api_access"]))
				require.Equal(t, !value, boolOrUnknown(t, planned["disabled"]))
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

			diags = validateAPIAccess(t, typeName, sc, map[string]any{"disabled": tftypes.UnknownValue, "enable_api_access": true})
			require.False(t, hasError(diags))

			diags = validateAPIAccess(t, typeName, sc, map[string]any{"disabled": true, "enable_api_access": tftypes.UnknownValue})
			require.False(t, hasError(diags))

			for _, value := range []bool{true, false} {
				diags = validateAPIAccess(t, typeName, sc, map[string]any{"disabled": !value, "enable_api_access": value})
				require.False(t, hasError(diags))

				diags = validateAPIAccess(t, typeName, sc, map[string]any{"disabled": value, "enable_api_access": value})
				require.Contains(t, errorDetails(diags), "contradicts")
			}
		})
	}
}

func TestAPIAccessStateCompatibility(t *testing.T) {
	for typeName, sc := range apiAccessResources {
		t.Run(typeName, func(t *testing.T) {
			require.Zero(t, sc.Version)
			for _, disabled := range []bool{true, false} {
				ctx := context.Background()
				resp, err := newProtocolServer(t).UpgradeResourceState(ctx, &tfprotov6.UpgradeResourceStateRequest{
					TypeName: typeName,
					Version:  0,
					RawState: &tfprotov6.RawState{JSON: fmt.Appendf(nil, `{"id":"P1","project_id":"P1","disabled":%t}`, disabled)},
				})
				require.NoError(t, err)
				require.Empty(t, resp.Diagnostics)
				value, err := resp.UpgradedState.Unmarshal(sc.Type().TerraformType(ctx))
				require.NoError(t, err)
				state := map[string]tftypes.Value{}
				require.NoError(t, value.As(&state))
				require.Equal(t, disabled, boolOrUnknown(t, state["disabled"]))
				require.Nil(t, boolOrUnknown(t, state["enable_api_access"]))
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

func hasError(diags []*tfprotov6.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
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
