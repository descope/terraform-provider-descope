package accesskey_test

import (
	"context"
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/accesskey"
	"github.com/descope/terraform-provider-descope/internal/provider"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccessKey(t *testing.T) {
	p := testacc.Project(t)
	r := testacc.Role(t)
	a := testacc.AccessKey(t)
	testacc.Run(t,
		// Test basic creation with required fields only
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
			`),
			Check: a.Check(map[string]any{
				"id":              testacc.AttributeIsSet,
				"project_id":      testacc.AttributeIsSet,
				"name":            a.Name,
				"description":     "",
				"status":          "active",
				"expire_time":     "0",
				"roles.#":         "0",
				"tenants.#":       "0",
				"permitted_ips.#": "0",
				"client_id":       testacc.AttributeIsSet,
				"cleartext":       testacc.AttributeIsSet,
			}),
		},
		// Test update of mutable fields
		resource.TestStep{
			Config: p.Config() + r.Config(
				`project_id = `+p.Path()+`.id`,
			) + a.Config(`
				project_id = `+p.Path()+`.id
				description = "Updated description"
				permitted_ips = ["10.0.0.0/8"]
				roles = [`+r.Path()+`.name]
			`),
			Check: a.Check(map[string]any{
				"description":     "Updated description",
				"permitted_ips.#": "1",
				"permitted_ips.0": "10.0.0.0/8",
				"roles.#":         "1",
				"roles.0":         r.Name,
			}),
		},
		// Test tenants attribute with non-existent tenant
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				tenants = [
					{
						tenant_id = "T2foo"
						roles = ["Viewer", "Editor"]
					},
				]
			`),
			ExpectError: regexp.MustCompile(`Tenant .* does not exist in project`),
		},
		// Test roles attribute with non-existent role
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				roles = ["Quux"]
			`),
			ExpectError: regexp.MustCompile(`Role .* does not exist in project`),
		},
		// Test roles conflict with a resource
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				roles = ["Viewer"]
				resource = {
					id = "testacc-resource"
					scopes = ["read"]
				}
			`),
			ExpectError: regexp.MustCompile(`The roles attribute cannot be set when resource is set`),
		},
		// Test custom claims as JSON string
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				custom_claims = jsonencode({ env = "staging" })
			`),
			Check: a.Check(map[string]any{
				"custom_claims": testacc.AttributeIsSet,
			}),
		},
		// Test deactivate via status update
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				status = "inactive"
			`),
			Check: a.Check(map[string]any{
				"status": "inactive",
			}),
		},
		// Test reactivate
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				status = "active"
			`),
			Check: a.Check(map[string]any{
				"status": "active",
			}),
		},
		// Test expire_time triggers replacement (RequiresReplace)
		resource.TestStep{
			Config: p.Config() + a.Config(`
				project_id = `+p.Path()+`.id
				expire_time = 1924991999
			`),
			Check: a.Check(map[string]any{
				"expire_time": "1924991999",
				"cleartext":   testacc.AttributeIsSet,
			}),
		},
		// Test import with composite ID
		resource.TestStep{
			ResourceName:      a.Path(),
			ImportState:       true,
			ImportStateIdFunc: testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
		},
		// Destroy resource
		resource.TestStep{
			Config:  p.Config() + a.Config(`project_id = `+p.Path()+`.id`),
			Destroy: true,
		},
	)
}

var resourceAttrTypes = map[string]attr.Type{"id": types.StringType, "scopes": types.SetType{ElemType: types.StringType}}

func resourceObject(id attr.Value, scopes ...string) types.Object {
	elems := []attr.Value{}
	for _, scope := range scopes {
		elems = append(elems, types.StringValue(scope))
	}
	return types.ObjectValueMust(resourceAttrTypes, map[string]attr.Value{"id": id, "scopes": types.SetValueMust(types.StringType, elems)})
}

func TestAccessKeyResourceUpdatesInPlace(t *testing.T) {
	null, unknown := types.ObjectNull(resourceAttrTypes), types.ObjectUnknown(resourceAttrTypes)
	r1 := resourceObject(types.StringValue("R1"), "read")
	testCases := []struct {
		name  string
		state types.Object
		plan  types.Object
	}{
		{"no resource is kept", null, null},
		{"adding a resource", null, r1},
		{"removing the resource", r1, null},
		{"changing the scopes", r1, resourceObject(types.StringValue("R1"), "read", "write")},
		{"changing the resource id", r1, resourceObject(types.StringValue("R2"), "read")},
		{"unknown resource id", r1, resourceObject(types.StringUnknown(), "read")},
		{"unknown resource", r1, unknown},
	}
	a, ok := accesskey.AccessKeyAttributes["resource"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected resource to be a single nested attribute")
	}
	raw := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := planmodifier.ObjectRequest{State: tfsdk.State{Raw: raw}, Plan: tfsdk.Plan{Raw: raw}, StateValue: tc.state, ConfigValue: tc.plan, PlanValue: tc.plan}
			for _, modifier := range a.PlanModifiers {
				resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}
				modifier.PlanModifyObject(context.Background(), req, resp)
				if resp.RequiresReplace {
					t.Errorf("expected the resource to be updated in place")
				}
			}
		})
	}
}

func TestAccessKeyResourceValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newAccessKeyModel(t, map[string]tftypes.Value{"resource": resourceValue(t, "R1", "write", "read")})
	expected := map[string]any{"id": "R1", "scopes": []string{"read", "write"}}
	if values := m.Values(h)["resource"]; !reflect.DeepEqual(values, expected) {
		t.Errorf("expected the resource to be sent as %v, got %v", expected, values)
	}
	if h.Diagnostics.HasError() {
		t.Errorf("expected no errors, got %v", h.Diagnostics)
	}

	m = newAccessKeyModel(t, nil)
	if values, ok := m.Values(h)["resource"]; !ok || values != nil {
		t.Errorf("expected a new key without a resource to send a null resource, got %v", values)
	}

	if _, ok := m.Values(h)["removeResource"]; ok {
		t.Errorf("expected a new key to not send removeResource")
	}

	m = newAccessKeyModel(t, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, "K1")})
	if values, ok := m.Values(h)["resource"]; ok {
		t.Errorf("expected an existing key without a resource to not send a resource, got %v", values)
	}
	if b, err := json.Marshal(m.Values(h)); err != nil || !strings.Contains(string(b), `"removeResource":true`) || strings.Contains(string(b), `"resource"`) {
		t.Errorf("expected the update request to contain removeResource and no resource, got %s (%v)", b, err)
	}

	m = newAccessKeyModel(t, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, "K1"), "resource": resourceValue(t, "R2", "read")})
	expected = map[string]any{"id": "R2", "scopes": []string{"read"}}
	if values := m.Values(h)["resource"]; !reflect.DeepEqual(values, expected) {
		t.Errorf("expected an existing key to send its resource as %v, got %v", expected, values)
	}
	if _, ok := m.Values(h)["removeResource"]; ok {
		t.Errorf("expected an existing key with a resource to not send removeResource")
	}
}

func TestAccessKeyResourceConflicts(t *testing.T) {
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	strs := func(typ tftypes.Type, values ...string) tftypes.Value {
		elems := []tftypes.Value{}
		for _, v := range values {
			elems = append(elems, str(v))
		}
		return tftypes.NewValue(typ, elems)
	}
	tenants := func(roles ...string) tftypes.Value {
		typ, ok := accessKeyObjectType(t).AttributeTypes["tenants"].(tftypes.List)
		if !ok {
			t.Fatalf("expected the tenants attribute to be a list")
		}
		tenantType, ok := typ.ElementType.(tftypes.Object)
		if !ok {
			t.Fatalf("expected the tenants attribute to be a list of objects")
		}
		tenant := tftypes.NewValue(tenantType, map[string]tftypes.Value{"tenant_id": str("T1"), "roles": strs(tenantType.AttributeTypes["roles"], roles...)})
		return tftypes.NewValue(typ, []tftypes.Value{tenant})
	}
	rolesType := accessKeyObjectType(t).AttributeTypes["roles"]
	testCases := []struct {
		name     string
		values   map[string]tftypes.Value
		conflict string
	}{
		{"roles conflict with a resource", map[string]tftypes.Value{"roles": strs(rolesType, "Viewer")}, "The roles attribute cannot be set when resource is set"},
		{"tenant roles conflict with a resource", map[string]tftypes.Value{"tenants": tenants("Viewer")}, "The roles of a tenant cannot be set when resource is set"},
		{"tenants without roles are allowed with a resource", map[string]tftypes.Value{"tenants": tenants()}, ""},
		{"no roles are allowed with a resource", map[string]tftypes.Value{}, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.values["resource"] = resourceValue(t, "R1", "read")
			h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
			newAccessKeyModel(t, tc.values).Values(h)
			if tc.conflict == "" {
				if h.Diagnostics.HasError() {
					t.Errorf("expected no errors, got %v", h.Diagnostics)
				}
				return
			}
			if !h.Diagnostics.HasError() || !strings.Contains(h.Diagnostics.Errors()[0].Detail(), tc.conflict) {
				t.Errorf("expected a conflict %q, got %v", tc.conflict, h.Diagnostics)
			}
		})
	}
}

func TestAccessKeyResourceSetValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	m := newAccessKeyModel(t, map[string]tftypes.Value{"resource": resourceValue(t, "R1", "read")})
	m.SetValues(h, map[string]any{"resource": map[string]any{"id": "R1", "scopes": []any{"write", "read"}}})
	expected := map[string]any{"id": "R1", "scopes": []string{"read", "write"}}
	if values := m.Values(h)["resource"]; !reflect.DeepEqual(values, expected) {
		t.Errorf("expected the resource scopes to be read back from the server as %v, got %v", expected, values)
	}

	for name, data := range map[string]map[string]any{
		"missing": {},
		"null":    {"resource": nil},
		"empty":   {"resource": map[string]any{}},
		"no id":   {"resource": map[string]any{"id": "", "scopes": []any{}}},
	} {
		m := newAccessKeyModel(t, map[string]tftypes.Value{"resource": resourceValue(t, "R1", "read")})
		m.SetValues(h, data)
		if !m.Resource.IsNull() {
			t.Errorf("expected a %s resource on the server to be read back as null, got %s", name, m.Resource)
		}
		m = newAccessKeyModel(t, nil)
		m.SetValues(h, data)
		if !m.Resource.IsNull() {
			t.Errorf("expected a %s resource on the server to keep a null state null, got %s", name, m.Resource)
		}
	}

	m = newAccessKeyModel(t, nil)
	m.SetValues(h, map[string]any{"resource": map[string]any{"id": "R2", "scopes": []any{"read"}}})
	expected = map[string]any{"id": "R2", "scopes": []string{"read"}}
	if values := m.Values(h)["resource"]; !reflect.DeepEqual(values, expected) {
		t.Errorf("expected a resource bound outside Terraform to be read into a null state as %v, got %v", expected, values)
	}
	if h.Diagnostics.HasError() {
		t.Errorf("expected no errors, got %v", h.Diagnostics)
	}
}

func accessKeyObjectType(t *testing.T) tftypes.Object {
	objType, ok := accesskey.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("expected the access key schema to be an object")
	}
	return objType
}

func resourceValue(t *testing.T, id string, scopes ...string) tftypes.Value {
	typ, ok := accessKeyObjectType(t).AttributeTypes["resource"].(tftypes.Object)
	if !ok {
		t.Fatalf("expected the resource attribute to be an object")
	}
	elems := []tftypes.Value{}
	for _, scope := range scopes {
		elems = append(elems, tftypes.NewValue(tftypes.String, scope))
	}
	return tftypes.NewValue(typ, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, id), "scopes": tftypes.NewValue(typ.AttributeTypes["scopes"], elems)})
}

func accessKeyRaw(t *testing.T, overrides map[string]tftypes.Value) tftypes.Value {
	objType := accessKeyObjectType(t)
	values := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	values["roles"] = tftypes.NewValue(objType.AttributeTypes["roles"], []tftypes.Value{})
	values["tenants"] = tftypes.NewValue(objType.AttributeTypes["tenants"], []tftypes.Value{})
	values["custom_claims"] = tftypes.NewValue(tftypes.String, "{}")
	values["custom_attributes"] = tftypes.NewValue(tftypes.String, "{}")
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func newAccessKeyModel(t *testing.T, overrides map[string]tftypes.Value) *accesskey.AccessKeyModel {
	ctx := context.Background()
	m := &accesskey.AccessKeyModel{}
	if diags := (tfsdk.Plan{Schema: accesskey.Schema, Raw: accessKeyRaw(t, overrides)}).Get(ctx, m); diags.HasError() {
		t.Fatalf("failed to build the access key model: %v", diags)
	}
	return m
}

func TestAccessKeyResourceRemovalModifyPlan(t *testing.T) {
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	testCases := []struct {
		name    string
		state   map[string]tftypes.Value
		plan    map[string]tftypes.Value
		invalid bool
	}{
		{"removing the resource of a key bound to a user", map[string]tftypes.Value{"id": str("K1"), "bound_user_id": str("U1"), "resource": resourceValue(t, "R1", "read")}, map[string]tftypes.Value{"id": str("K1"), "bound_user_id": str("U1")}, true},
		{"changing the scopes of a key bound to a user", map[string]tftypes.Value{"id": str("K1"), "bound_user_id": str("U1"), "resource": resourceValue(t, "R1", "read")}, map[string]tftypes.Value{"id": str("K1"), "bound_user_id": str("U1"), "resource": resourceValue(t, "R1", "write")}, false},
		{"removing the resource of a company key", map[string]tftypes.Value{"id": str("K1"), "resource": resourceValue(t, "R1", "read")}, map[string]tftypes.Value{"id": str("K1")}, false},
		{"a key bound to a user without a resource", map[string]tftypes.Value{"id": str("K1"), "bound_user_id": str("U1")}, map[string]tftypes.Value{"id": str("K1"), "bound_user_id": str("U1")}, false},
		{"create", nil, map[string]tftypes.Value{"bound_user_id": str("U1")}, false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
			plan, state := newAccessKeyModel(t, tc.plan), newAccessKeyModel(t, tc.state)
			plan.ModifyPlan(h, plan, state)
			if h.Diagnostics.HasError() != tc.invalid {
				t.Errorf("expected invalid=%v, got %v", tc.invalid, h.Diagnostics)
			}
		})
	}
}

// The resource's plan runs attribute plan modifiers first: a RequiresReplace attribute that changes replaces the key, and
// the new key is created without a resource, so the removal check gets no state and passes
func TestAccessKeyResourceRemovalPlannedReplace(t *testing.T) {
	ctx := context.Background()
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	num := func(v int64) tftypes.Value { return tftypes.NewValue(tftypes.Number, v) }
	state := map[string]tftypes.Value{"id": str("K1"), "project_id": str("P1"), "bound_user_id": str("U1"), "expire_time": num(0), "resource": resourceValue(t, "R1", "read")}
	testCases := []struct {
		name    string
		plan    map[string]tftypes.Value
		invalid bool
	}{
		{"keeping the key", map[string]tftypes.Value{"id": str("K1"), "project_id": str("P1"), "bound_user_id": str("U1"), "expire_time": num(0)}, true},
		{"replacing the key for another user", map[string]tftypes.Value{"id": str("K1"), "project_id": str("P1"), "bound_user_id": str("U2"), "expire_time": num(0)}, false},
		{"replacing the key for another expire time", map[string]tftypes.Value{"id": str("K1"), "project_id": str("P1"), "bound_user_id": str("U1"), "expire_time": num(100)}, false},
	}
	var r fwresource.ResourceWithModifyPlan
	for _, newResource := range provider.NewDescopeProvider("test")().Resources(ctx) {
		metadata := fwresource.MetadataResponse{}
		res := newResource()
		res.Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "descope"}, &metadata)
		if metadata.TypeName == "descope_access_key" {
			r, _ = res.(fwresource.ResourceWithModifyPlan)
		}
	}
	if r == nil {
		t.Fatalf("expected the descope_access_key resource to modify plans")
	}
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			planRaw := accessKeyRaw(t, tc.plan)
			req := fwresource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planRaw},
				Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
				State:  tfsdk.State{Schema: schemaResp.Schema, Raw: accessKeyRaw(t, state)},
			}
			resp := &fwresource.ModifyPlanResponse{Plan: req.Plan}
			r.ModifyPlan(ctx, req, resp)
			if resp.Diagnostics.HasError() != tc.invalid {
				t.Errorf("expected invalid=%v, got %v", tc.invalid, resp.Diagnostics)
			}
		})
	}
}
