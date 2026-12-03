package inboundapp_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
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
)

func newTokenHook(flowID string, grants []string, timeoutMs int64, failOpen bool) *inboundapp.TokenHookSettingsModel {
	return &inboundapp.TokenHookSettingsModel{FlowID: types.StringValue(flowID), Grants: strsetattr.Value(grants), TimeoutMs: types.Int64Value(timeoutMs), FailOpen: types.BoolValue(failOpen)}
}

func TestInboundAppTokenHookValidation(t *testing.T) {
	testCases := []struct {
		name  string
		hook  *inboundapp.TokenHookSettingsModel
		valid bool
	}{
		{"flow with grants", newTokenHook("token-hook", []string{"client_credentials", "refresh_token"}, 3000, true), true},
		{"flow without grants", newTokenHook("token-hook", nil, 0, false), false},
		{"no flow removes the hook", newTokenHook("", nil, 0, false), true},
		{"no flow with grants", newTokenHook("", []string{"client_credentials"}, 0, false), false},
		{"no flow with a timeout", newTokenHook("", nil, 1000, false), false},
		{"no flow with fail open", newTokenHook("", nil, 0, true), false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if diags := validate(t, tc.hook); diags.HasError() == tc.valid {
				t.Errorf("expected valid=%t, got %v", tc.valid, diags)
			}
		})
	}
	t.Run("unknown grants are not validated", func(t *testing.T) {
		hook := newTokenHook("token-hook", nil, 0, false)
		hook.Grants = strsetattr.Type{SetValue: types.SetUnknown(types.StringType)}
		if diags := validate(t, hook); diags.HasError() {
			t.Errorf("expected unknown grants to pass validation, got %v", diags)
		}
	})
}

func TestInboundAppTokenHookEmptyFlowID(t *testing.T) {
	attr, ok := inboundapp.TokenHookSettingsAttributes["flow_id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected flow_id to be a string attribute")
	}
	resp := &validator.StringResponse{}
	for _, v := range attr.Validators {
		v.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("flow_id"), ConfigValue: types.StringValue("")}, resp)
	}
	if resp.Diagnostics.HasError() {
		t.Errorf("expected an empty flow_id to be accepted, got %v", resp.Diagnostics)
	}
}

func TestInboundAppTokenHookOmittedPlan(t *testing.T) {
	ctx := context.Background()
	attr, ok := inboundapp.InboundAppAttributes["token_hook_settings"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected token_hook_settings to be a single nested attribute")
	}
	objType, ok := inboundapp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("expected the inbound app schema to be an object")
	}
	values := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	existing := tfsdk.State{Schema: inboundapp.Schema, Raw: tftypes.NewValue(objType, values)}
	stored := objattr.Value(newTokenHook("token-hook", []string{"jwt_bearer"}, 0, false)).ObjectValue
	testCases := []struct {
		name     string
		state    tfsdk.State
		value    types.Object
		expected string
	}{
		{"no stored hook plans null", existing, types.ObjectNull(stored.AttributeTypes(ctx)), "null"},
		{"stored hook is kept", existing, stored, "known"},
		{"create leaves it to the server", tfsdk.State{Schema: inboundapp.Schema, Raw: tftypes.NewValue(objType, nil)}, types.ObjectNull(stored.AttributeTypes(ctx)), "unknown"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := planmodifier.ObjectRequest{State: tc.state, StateValue: tc.value, PlanValue: types.ObjectUnknown(stored.AttributeTypes(ctx)), ConfigValue: types.ObjectNull(stored.AttributeTypes(ctx))}
			resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}
			for _, m := range attr.PlanModifiers {
				req.PlanValue = resp.PlanValue
				m.PlanModifyObject(ctx, req, resp)
			}
			got := "known"
			if resp.PlanValue.IsNull() {
				got = "null"
			} else if resp.PlanValue.IsUnknown() {
				got = "unknown"
			}
			if got != tc.expected {
				t.Errorf("expected an omitted hook to be planned as %s, got %v", tc.expected, resp.PlanValue)
			}
		})
	}
}

func TestInboundAppTokenHookReadBack(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	m.SetValues(h, map[string]any{"tokenHookSettings": map[string]any{"flowId": "token-hook", "grants": []any{"jwt_bearer"}}})
	if hook := toTokenHook(t, m.TokenHookSettings); hook.FlowID.ValueString() != "token-hook" {
		t.Errorf("expected a hook set outside Terraform to be read into a null state, got %v", m.TokenHookSettings)
	}

	m = newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	m.SetValues(h, map[string]any{})
	if !m.TokenHookSettings.IsNull() {
		t.Errorf("expected an app without a hook to keep a null state, got %v", m.TokenHookSettings)
	}
}

func TestInboundAppTokenHookValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	m.TokenHookSettings = objattr.Value(newTokenHook("token-hook", []string{"token_exchange", "client_credentials"}, 3000, true))
	expected := map[string]any{"flowId": "token-hook", "grants": []string{"client_credentials", "token_exchange"}, "timeoutMs": int64(3000), "failOpen": true}
	if values := m.Values(h)["tokenHookSettings"]; fmt.Sprint(values) != fmt.Sprint(expected) {
		t.Errorf("expected token hook settings to be sent as %v, got %v", expected, values)
	}

	m.TokenHookSettings = objattr.Value[inboundapp.TokenHookSettingsModel](nil)
	if values, ok := m.Values(h)["tokenHookSettings"]; !ok || values != nil {
		t.Errorf("expected omitted token hook settings to be sent as null so the stored hook is kept, got %v", values)
	}
}

func TestInboundAppTokenHookSetValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newInboundAppModel(t, tftypes.NewValue(tftypes.String, "confidential"))
	m.TokenHookSettings = objattr.Value(newTokenHook("old-hook", []string{"refresh_token"}, 3000, true))

	m.SetValues(h, map[string]any{"tokenHookSettings": map[string]any{"flowId": "token-hook", "grants": []any{"jwt_bearer"}}})
	hook := toTokenHook(t, m.TokenHookSettings)
	if hook.FlowID.ValueString() != "token-hook" || fmt.Sprint(hook.Grants.Elements()) != `["jwt_bearer"]` {
		t.Errorf("expected the server's flow and grants to be adopted, got %v", m.TokenHookSettings)
	}
	if hook.TimeoutMs.ValueInt64() != 0 || hook.FailOpen.ValueBool() {
		t.Errorf("expected a timeout and fail open omitted by the server to be read back as their defaults, got %v", m.TokenHookSettings)
	}

	m.TokenHookSettings = objattr.Value(newTokenHook("", nil, 0, false))
	m.SetValues(h, map[string]any{})
	if hook := toTokenHook(t, m.TokenHookSettings); hook.FlowID.ValueString() != "" {
		t.Errorf("expected a removed hook omitted by the server to keep the planned empty settings, got %v", m.TokenHookSettings)
	}

	m.TokenHookSettings = objattr.Value(newTokenHook("token-hook", []string{"jwt_bearer"}, 0, false))
	m.SetValues(h, map[string]any{})
	if !m.TokenHookSettings.IsNull() {
		t.Errorf("expected a hook removed outside Terraform to be read back as null, got %v", m.TokenHookSettings)
	}
}

func toTokenHook(t *testing.T, o objattr.Type[inboundapp.TokenHookSettingsModel]) *inboundapp.TokenHookSettingsModel {
	t.Helper()
	if o.IsNull() || o.IsUnknown() {
		t.Fatalf("expected token hook settings, got %v", o)
	}
	hook, diags := o.ToObject(context.Background())
	if diags.HasError() {
		t.Fatalf("failed to read token hook settings: %v", diags)
	}
	return hook
}

func TestInboundAppTokenHookConfigValidation(t *testing.T) {
	p := testacc.Project(t)
	a := testacc.InboundApp(t)
	testacc.Run(t,
		// A hook flow needs at least one grant to run on
		resource.TestStep{
			PlanOnly: true,
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				token_hook_settings = {
					flow_id = "token-hook"
				}
			`),
			ExpectError: regexp.MustCompile(`grants field requires at least one entry`),
		},
		// An empty flow_id is accepted, as it removes the hook
		resource.TestStep{
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				token_hook_settings = {
					flow_id = ""
				}
			`),
		},
		// Only the grants a hook can run on are accepted
		resource.TestStep{
			PlanOnly: true,
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				token_hook_settings = {
					flow_id = "token-hook"
					grants  = ["authorization_code"]
				}
			`),
			ExpectError: regexp.MustCompile(`(?s)value must\s+be one of`),
		},
		// The timeout is capped at 5 seconds
		resource.TestStep{
			PlanOnly: true,
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				token_hook_settings = {
					flow_id    = "token-hook"
					grants     = ["client_credentials"]
					timeout_ms = 6000
				}
			`),
			ExpectError: regexp.MustCompile(`timeout_ms`),
		},
	)
}
