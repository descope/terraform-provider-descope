package policyrule_test

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/policyrule"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

func TestPolicyRuleConditionValue(t *testing.T) {
	values := func(value string) (any, diag.Diagnostics) {
		diags := diag.Diagnostics{}
		m := &policyrule.PolicyRuleConditionModel{Key: stringattr.Value("client.name"), Operator: stringattr.Value("equal"), Value: stringattr.Value(value)}
		return m.Values(helpers.NewHandler(t.Context(), &diags))["value"], diags
	}
	for value, expected := range map[string]any{`"a"`: "a", `true`: true, `["a", "b"]`: []any{"a", "b"}} {
		actual, diags := values(value)
		require.False(t, diags.HasError())
		require.Equal(t, expected, actual)
	}
	_, diags := values("example")
	require.True(t, diags.HasError())
	require.Contains(t, diags[0].Detail(), "The value of the client.name condition must be a JSON document")
}

func TestPolicyRuleReadsDuplicateStrings(t *testing.T) {
	diags := diag.Diagnostics{}
	h := helpers.NewHandler(t.Context(), &diags)
	m := &policyrule.PolicyRuleModel{}
	m.SetValues(h, map[string]any{
		"principalSelector": []any{"b", "a", "b"},
		"resourceTargets":   []any{map[string]any{"type": "api", "ids": []any{"R1", "R1"}}},
	})
	require.False(t, diags.HasError())
	require.Equal(t, []string{"a", "b"}, slices.Collect(strsetattr.Iterator(m.PrincipalIDs, h)))
	for target := range listattr.Iterator(m.ResourceTargets, h) {
		require.Equal(t, []string{"R1"}, slices.Collect(strsetattr.Iterator(target.IDs, h)))
	}
}

func TestPolicyRule(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.PolicyRule(t)
	api := testacc.APIResource(t)
	app := testacc.InboundApp(t)
	project := `project_id = "` + projectID + `"`
	references := api.Config(project, `uris = ["https://`+api.Name+`.example.com"]`) + app.Config(project, `deletion_protection = false`)
	required := []string{
		project,
		`rule_family = "resource_access"`,
		`action_kinds = ["user_access"]`,
		`effect = "permit"`,
		`principal_type = "any"`,
		`resource_targets = [{ type = "any" }]`,
	}

	var ruleID string
	captureID := func(s string) error {
		ruleID = s
		return nil
	}
	sameID := func(s string) error {
		if s != ruleID {
			return fmt.Errorf("expected id to be preserved as %s, got %s", ruleID, s)
		}
		return nil
	}

	testacc.RunWithDestroyCheck(t, "descope_policy_rule",
		// create with every attribute
		resource.TestStep{
			Config: references + r.Config(project,
				`description = "partner apps"`,
				`enabled = true`,
				`rule_family = "resource_access"`,
				`action_kinds = ["user_access", "client_access"]`,
				`effect = "permit"`,
				`principal_type = "client"`,
				`principal_ids = [`+app.Path()+`.id]`,
				`resource_targets = [{ type = "api", ids = [`+api.Path()+`.id] }]`,
				`grants = [{ scopes = ["read", "write"], allowed_audiences = ["https://`+api.Name+`.example.com"] }]`,
				`conditions = [
					{ key = "client.name", operator = "equal", value = jsonencode("partner") },
					{ key = "client.tags", operator = "in", value = jsonencode(["a", "b"]) },
				]`,
				`expire_time = 2000000000`,
			),
			Check: r.Check(map[string]any{
				"id":                           captureID,
				"project_id":                   projectID,
				"name":                         r.Name,
				"description":                  "partner apps",
				"enabled":                      true,
				"rule_family":                  "resource_access",
				"action_kinds.#":               2,
				"effect":                       "permit",
				"principal_type":               "client",
				"principal_ids.#":              1,
				"resource_targets.#":           1,
				"resource_targets.0.type":      "api",
				"resource_targets.0.ids.#":     1,
				"grants.#":                     1,
				"grants.0.scopes.#":            2,
				"grants.0.allowed_audiences.#": 1,
				"grants.0.all_scopes":          false,
				"conditions.#":                 2,
				"conditions.0.key":             "client.name",
				"conditions.0.operator":        "equal",
				"conditions.0.value":           `"partner"`,
				"conditions.1.value":           `["a","b"]`,
				"expire_time":                  2000000000,
				"created_time":                 testacc.AttributeMatchesPattern(`^[1-9][0-9]+$`),
			}),
		},
		// import
		resource.TestStep{
			ResourceName:      r.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(r.Path(), "project_id", "id"),
		},
		// update in place
		resource.TestStep{
			Config: references + r.Config(append(required, `enabled = true`, `grants = [{ all_scopes = true }]`)...),
			Check: r.Check(map[string]any{
				"id":                      sameID,
				"enabled":                 true,
				"principal_type":          "any",
				"resource_targets.0.type": "any",
				"grants.0.all_scopes":     true,
				"grants.0.scopes.#":       0,
			}),
		},
		// import a grant of every scope
		resource.TestStep{
			ResourceName:      r.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(r.Path(), "project_id", "id"),
		},
		// remove every optional attribute
		resource.TestStep{
			Config: references + r.Config(required...),
			Check: r.Check(map[string]any{
				"id":              sameID,
				"description":     "",
				"enabled":         false,
				"principal_ids.#": 0,
				"grants.#":        0,
				"conditions.#":    0,
				"expire_time":     0,
			}),
		},
	)
}

func TestPolicyRuleInvalid(t *testing.T) {
	projectID := testacc.ProjectID(t)
	r := testacc.PolicyRule(t)
	config := func(target, value string) string {
		return r.Config(`project_id = "`+projectID+`"`, `rule_family = "resource_access"`, `action_kinds = ["user_access"]`, `effect = "forbid"`, `principal_type = "any"`,
			`resource_targets = [`+target+`]`, `conditions = [{ key = "client.name", operator = "equal", value = `+value+` }]`)
	}

	testacc.Run(t,
		// a condition value that is not a JSON document
		resource.TestStep{
			Config:      config(`{ type = "any" }`, `"example"`),
			ExpectError: regexp.MustCompile(`must be a JSON\s+document`),
		},
		// a rule with no resource targets
		resource.TestStep{
			Config:      config("", `jsonencode("example")`),
			ExpectError: regexp.MustCompile(`at least 1`),
		},
	)
}
