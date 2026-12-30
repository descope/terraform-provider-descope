package policyrule_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/policyrule"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

func TestPolicyRuleConditionValue(t *testing.T) {
	for value, expected := range map[string]any{`"admin"`: "admin", `true`: true, `["a","b"]`: []any{"a", "b"}} {
		diags := diag.Diagnostics{}
		h := helpers.NewHandler(context.Background(), &diags)
		m := &policyrule.PolicyRuleConditionModel{Key: types.StringValue("user.customAttributes.plan"), Operator: types.StringValue("equal"), Value: types.StringValue(value)}
		m.Validate(h)
		require.False(t, diags.HasError())
		require.Equal(t, expected, m.Values(h)["value"])

		read := &policyrule.PolicyRuleConditionModel{}
		read.SetValues(h, map[string]any{"key": "user.customAttributes.plan", "operator": "equal", "value": expected})
		require.Equal(t, value, read.Value.ValueString())
	}
}

func TestPolicyRuleDuplicateValues(t *testing.T) {
	diags := diag.Diagnostics{}
	h := helpers.NewHandler(context.Background(), &diags)
	m := &policyrule.PolicyRuleModel{}
	m.SetValues(h, map[string]any{
		"actionKinds":       []any{"user_access", "user_access"},
		"principalSelector": []any{"b", "a", "b"},
		"resourceTargets":   []any{map[string]any{"type": "api", "ids": []any{"r", "r"}}},
		"grants":            []any{map[string]any{"scopes": []any{"s", "s"}, "allowedAudiences": nil}},
	})
	require.False(t, diags.HasError())
	require.Len(t, m.ActionKinds.Elements(), 1)
	require.Len(t, m.PrincipalSelector.Elements(), 2)
	require.Len(t, m.ResourceTargets.Elements(), 1)
	require.Len(t, m.Grants.Elements(), 1)
}

func TestPolicyRule(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.PolicyRule(t)
	app := testacc.InboundApp(t)
	api := testacc.APIResource(t)
	project := `project_id = "` + projectID + `"`
	uri := "https://api.example.com/" + r.Name
	base := app.Config(project, `client_type = "confidential"`, `deletion_protection = false`) + api.Config(project, `uris = ["`+uri+`"]`)

	required := []string{
		project,
		`rule_family = "resource_access"`,
		`action_kinds = ["user_access"]`,
		`effect = "permit"`,
		`principal_type = "any"`,
		`resource_targets = [{ type = "any" }]`,
	}
	full := []string{
		project,
		`description = "let the partner app read orders"`,
		`enabled = true`,
		`rule_family = "resource_access"`,
		`action_kinds = ["user_access", "client_access"]`,
		`effect = "permit"`,
		`principal_type = "client"`,
		`principal_selector = [` + app.Path() + `.id]`,
		`resource_targets = [{ type = "api", ids = [` + api.Path() + `.id] }]`,
		`grants = [{ scopes = ["orders:read", "orders:write"], allowed_audiences = ["` + uri + `"] }]`,
		`conditions = [
			{ key = "client.name", operator = "in", value = jsonencode(["partner", "orders"]) },
			{ key = "client.isPoppy", operator = "equal", value = jsonencode(false) },
			{ key = "client.name", operator = "contains", value = jsonencode("part") },
		]`,
		`expire_time = 2000000000`,
	}
	fullChecks := map[string]any{
		"id":                             testacc.AttributeIsSet,
		"project_id":                     projectID,
		"name":                           r.Name,
		"description":                    "let the partner app read orders",
		"enabled":                        true,
		"rule_family":                    "resource_access",
		"action_kinds.#":                 2,
		"effect":                         "permit",
		"principal_type":                 "client",
		"principal_selector.#":           1,
		"resource_targets.#":             1,
		"resource_targets.0.type":        "api",
		"resource_targets.0.ids.#":       1,
		"resource_targets.0.all_of_type": false,
		"grants.#":                       1,
		"grants.0.scopes.#":              2,
		"grants.0.allowed_audiences.#":   1,
		"conditions.#":                   3,
		"conditions.0.value":             `["partner","orders"]`,
		"conditions.1.value":             `false`,
		"conditions.2.value":             `"part"`,
		"expire_time":                    2000000000,
	}
	importStep := resource.TestStep{
		ResourceName:      r.Path(),
		ImportState:       true,
		ImportStateVerify: true,
		ImportStateIdFunc: testacc.GenerateImportStateID(r.Path(), "project_id", "id"),
	}

	testacc.RunWithDestroyCheck(t, "descope_policy_rule",
		// create with every attribute
		resource.TestStep{
			Config: base + r.Config(full...),
			Check:  r.Check(fullChecks),
		},
		// import
		importStep,
		// update in place
		resource.TestStep{
			Config: base + r.Config(append(required, `enabled = true`, `description = "any app"`, `grants = [{ all_scopes = true }]`)...),
			Check: r.Check(map[string]any{
				"description":              "any app",
				"principal_type":           "any",
				"principal_selector.#":     0,
				"resource_targets.0.type":  "any",
				"resource_targets.0.ids.#": 0,
				"grants.0.all_scopes":      true,
				"grants.0.scopes.#":        0,
				"conditions.#":             0,
			}),
		},
		// import with all scopes granted
		importStep,
		// removing the optional attributes resets them
		resource.TestStep{
			Config: base + r.Config(required...),
			Check: r.Check(map[string]any{
				"description":          "",
				"enabled":              false,
				"principal_selector.#": 0,
				"grants.#":             0,
				"conditions.#":         0,
				"expire_time":          0,
			}),
		},
	)
}

func TestPolicyRuleEvaluationOrder(t *testing.T) {
	proj := testacc.Project(t)
	rules := map[string]*testacc.Resource{}
	for _, id := range []string{"a", "b", "c"} {
		r := testacc.PolicyRule(t)
		r.ID = id
		r.Name += "-" + id
		rules[id] = r
	}
	rule := func(id string, extras ...string) string {
		return rules[id].Config(append(extras,
			`project_id = `+proj.Path()+`.id`,
			`rule_family = "resource_access"`,
			`action_kinds = ["user_access"]`,
			`effect = "permit"`,
			`principal_type = "any"`,
			`resource_targets = [{ type = "any" }]`,
		)...)
	}
	config := func(order ...string) string {
		s := proj.Config()
		for i, id := range order {
			extras := []string{fmt.Sprintf(`evaluation_order = %d`, i+1)}
			if i > 0 {
				extras = append(extras, `depends_on = [`+rules[order[i-1]].Path()+`]`)
			}
			s += rule(id, extras...)
		}
		return s
	}
	checks := func(order ...string) resource.TestCheckFunc {
		var funcs []resource.TestCheckFunc
		for i, id := range order {
			funcs = append(funcs, rules[id].Check(map[string]any{"evaluation_order": i + 1}))
		}
		return resource.ComposeTestCheckFunc(funcs...)
	}

	testacc.Run(t,
		// create the rules in order
		resource.TestStep{
			Config: config("a", "b", "c"),
			Check:  checks("a", "b", "c"),
		},
		// move the last rule to the front
		resource.TestStep{
			Config: config("c", "a", "b"),
			Check:  checks("c", "a", "b"),
		},
		// import
		resource.TestStep{
			ResourceName:      rules["b"].Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(rules["b"].Path(), "project_id", "id"),
		},
		// removing the attribute keeps the stored order
		resource.TestStep{
			Config: proj.Config() + rule("a") + rule("b") + rule("c"),
			Check:  checks("c", "a", "b"),
		},
	)
}

func TestPolicyRuleInvalid(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.PolicyRule(t)
	testacc.Run(t,
		// a condition value has to be JSON encoded
		resource.TestStep{
			Config: r.Config(
				`project_id = "`+projectID+`"`,
				`rule_family = "resource_access"`,
				`action_kinds = ["user_access"]`,
				`effect = "permit"`,
				`principal_type = "any"`,
				`resource_targets = [{ type = "any" }]`,
				`conditions = [{ key = "client.name", operator = "equal", value = "partner" }]`,
			),
			ExpectError: regexp.MustCompile(`must be valid JSON`),
		},
	)
}
