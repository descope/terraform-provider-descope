package resources_test

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/models/attribute"
	"github.com/descope/terraform-provider-descope/internal/models/inboundapp"
	"github.com/descope/terraform-provider-descope/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

// Terraform plans a replace in two calls: one with the prior state, whose planned values only decide which RequiresReplace
// attributes changed, and one with a null prior state that produces the plan it shows. The model's ModifyPlan gets a zero
// state in both, so a public inbound app replaced by a confidential one plans the create-time grant types in both calls.
func TestReplacingAnInboundAppPlansLikeACreate(t *testing.T) {
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(provider.NewDescopeProvider("test")())()
	require.NoError(t, err)

	appType, ok := inboundapp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	value := func(values map[string]any) tftypes.Value {
		attrs := map[string]tftypes.Value{}
		for name, typ := range appType.AttributeTypes {
			attrs[name] = tftypes.NewValue(typ, values[name])
		}
		return tftypes.NewValue(appType, attrs)
	}
	dynamic := func(v tftypes.Value) *tfprotov6.DynamicValue {
		dv, err := tfprotov6.NewDynamicValue(appType, v)
		require.NoError(t, err)
		return &dv
	}

	config := map[string]any{"project_id": "P1", "name": "app", "deletion_protection": false, "client_type": "confidential"}
	prior := map[string]any{"id": "A1", "client_id": "C1", "client_secret": "S1", "authorization_code_disabled": false, "client_credentials_disabled": true, "refresh_token_disabled": false, "jwt_bearer_disabled": true, "device_code_disabled": false, "token_exchange_disabled": false}
	for name, v := range config {
		prior[name] = v
	}
	prior["client_type"] = "public"
	proposed := map[string]any{}
	for name, v := range prior {
		proposed[name] = v
	}
	proposed["client_type"] = "confidential"

	plan := func(priorState, proposedNewState tftypes.Value) map[string]tftypes.Value {
		resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
			TypeName:         "descope_inbound_app",
			PriorState:       dynamic(priorState),
			ProposedNewState: dynamic(proposedNewState),
			Config:           dynamic(value(config)),
		})
		require.NoError(t, err)
		for _, d := range resp.Diagnostics {
			require.NotEqual(t, tfprotov6.DiagnosticSeverityError, d.Severity, d.Detail)
		}
		planned, err := resp.PlannedState.Unmarshal(appType)
		require.NoError(t, err)
		attrs := map[string]tftypes.Value{}
		require.NoError(t, planned.As(&attrs))
		if !priorState.IsNull() {
			require.Contains(t, resp.RequiresReplace, tftypes.NewAttributePath().WithAttributeName("client_type"))
		}
		return attrs
	}

	replace := plan(value(prior), value(proposed))
	create := plan(tftypes.NewValue(appType, nil), value(config))
	for _, name := range []string{"authorization_code_disabled", "client_credentials_disabled", "refresh_token_disabled", "jwt_bearer_disabled", "device_code_disabled", "token_exchange_disabled"} {
		require.True(t, tftypes.NewValue(tftypes.Bool, false).Equal(replace[name]), "expected %s to be planned as false on replace, got %s", name, replace[name])
		require.True(t, create[name].Equal(replace[name]), "expected %s to be planned the same in both replace calls, got %s and %s", name, replace[name], create[name])
	}
}

func TestUserAttributeTenantLevelReplacement(t *testing.T) {
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(provider.NewDescopeProvider("test")())()
	require.NoError(t, err)

	attributeType, ok := attribute.UserAttributeSchema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	dynamic := func(name string, tenantLevel any) *tfprotov6.DynamicValue {
		values := map[string]any{"id": "tier", "project_id": "P1", "name": name, "type": "string", "tenant_level": tenantLevel}
		attrs := map[string]tftypes.Value{}
		for name, typ := range attributeType.AttributeTypes {
			attrs[name] = tftypes.NewValue(typ, values[name])
		}
		dv, err := tfprotov6.NewDynamicValue(attributeType, tftypes.NewValue(attributeType, attrs))
		require.NoError(t, err)
		return &dv
	}

	for name, test := range map[string]struct {
		state, config any
		planned       any
		replaced      bool
	}{
		"state from an older version": {state: nil, config: nil, planned: false, replaced: false},
		"disabled on older state":     {state: nil, config: false, planned: false, replaced: false},
		"enabled on older state":      {state: nil, config: true, planned: true, replaced: true},
		"unchanged":                   {state: true, config: true, planned: true, replaced: false},
		"enabled":                     {state: false, config: true, planned: true, replaced: true},
		"disabled":                    {state: true, config: false, planned: false, replaced: true},
		"removed":                     {state: true, config: nil, planned: false, replaced: true},
		"unknown":                     {state: false, config: tftypes.UnknownValue, planned: tftypes.UnknownValue, replaced: true},
	} {
		t.Run(name, func(t *testing.T) {
			proposed := test.config
			if proposed == nil {
				proposed = test.state
			}
			resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
				TypeName:         "descope_user_attribute",
				PriorState:       dynamic("Tier", test.state),
				ProposedNewState: dynamic("Tier Updated", proposed),
				Config:           dynamic("Tier Updated", test.config),
			})
			require.NoError(t, err)
			for _, d := range resp.Diagnostics {
				require.NotEqual(t, tfprotov6.DiagnosticSeverityError, d.Severity, d.Detail)
			}
			planned, err := resp.PlannedState.Unmarshal(attributeType)
			require.NoError(t, err)
			attrs := map[string]tftypes.Value{}
			require.NoError(t, planned.As(&attrs))
			require.True(t, tftypes.NewValue(tftypes.Bool, test.planned).Equal(attrs["tenant_level"]), "got %s", attrs["tenant_level"])
			if test.replaced {
				require.Contains(t, resp.RequiresReplace, tftypes.NewAttributePath().WithAttributeName("tenant_level"))
			} else {
				require.Empty(t, resp.RequiresReplace)
			}
		})
	}
}
