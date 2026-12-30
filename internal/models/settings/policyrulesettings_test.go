package settings_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/settings"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

func TestPolicyRuleSettingsPlansUnconfiguredDefaultAction(t *testing.T) {
	planned := func(stored string, planRules, stateRules []string) stringattr.Type {
		diags := diag.Diagnostics{}
		m := &settings.PolicyRuleSettingsModel{DefaultAction: stringattr.Value(stored), RuleIDs: strlistattr.Value(planRules)}
		state := &settings.PolicyRuleSettingsModel{DefaultAction: stringattr.Value(stored), RuleIDs: strlistattr.Value(stateRules)}
		m.ModifyPlan(helpers.NewHandler(t.Context(), &diags), &settings.PolicyRuleSettingsModel{DefaultAction: types.StringNull()}, state)
		return m.DefaultAction
	}
	require.True(t, planned("", []string{"a"}, nil).IsUnknown())
	require.Equal(t, stringattr.Value(""), planned("", []string{"a"}, []string{"a"}))
	require.True(t, planned("allow", []string{"b", "a"}, []string{"a", "b"}).IsUnknown())
	require.Equal(t, stringattr.Value("block"), planned("block", []string{"a"}, []string{"a"}))
}

func TestPolicyRuleSettings(t *testing.T) {
	proj := testacc.Project(t)
	project := `project_id = ` + proj.Path() + `.id`
	p := testacc.PolicyRuleSettings(t)
	rules := map[string]*testacc.Resource{}
	for _, id := range []string{"a", "b", "c", "d"} {
		r := testacc.PolicyRule(t)
		r.ID = id
		r.Name += "-" + id
		rules[id] = r
	}
	config := func(defaultAction string, order []string, extra ...string) string {
		s := proj.Config()
		ids := []string{}
		for _, id := range slices.Compact(slices.Sorted(slices.Values(append(order, extra...)))) {
			s += rules[id].Config(project, `rule_family = "resource_access"`, `action_kinds = ["user_access"]`, `effect = "permit"`, `principal_type = "any"`, `resource_targets = [{ type = "any" }]`)
		}
		for _, id := range order {
			ids = append(ids, rules[id].Path()+".id")
		}
		attributes := []string{project, `rule_ids = [` + strings.Join(ids, ", ") + `]`}
		if defaultAction != "" {
			attributes = append(attributes, `default_action = "`+defaultAction+`"`)
		}
		return s + p.Block(attributes...)
	}
	testacc.Run(t,
		// the rules must be listed, even when there are none
		resource.TestStep{
			Config:      proj.Config() + p.Block(project),
			ExpectError: regexp.MustCompile(`"rule_ids" is required`),
		},
		// settings of a project with no rules
		resource.TestStep{
			Config: proj.Config() + p.Block(project, `rule_ids = []`),
			Check:  p.Check(map[string]any{"rule_ids.#": 0}),
		},
		// create rules and their order, leaving the default action to the server
		resource.TestStep{
			Config: config("", []string{"a", "b", "c"}),
			Check:  orderChecks(p, rules, "a", "b", "c"),
		},
		// reorder without touching the rules
		resource.TestStep{
			Config: config("allow", []string{"c", "a", "b"}),
			Check:  resource.ComposeTestCheckFunc(p.Check(map[string]any{"default_action": "allow"}), orderChecks(p, rules, "c", "a", "b")),
		},
		// delete a rule along with its reference and insert a new one in the middle
		resource.TestStep{
			Config: config("block", []string{"c", "d", "a"}),
			Check:  resource.ComposeTestCheckFunc(p.Check(map[string]any{"default_action": "block"}), orderChecks(p, rules, "c", "d", "a")),
		},
		// import
		resource.TestStep{
			ResourceName:      p.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(p.Path(), "project_id"),
		},
		// a rule left out of the order is created but leaves the settings out of sync
		resource.TestStep{
			Config:             config("block", []string{"c", "d", "a"}, "b"),
			ExpectNonEmptyPlan: true,
		},
		// applying the settings without the rule fails
		resource.TestStep{
			Config:      config("block", []string{"c", "d", "a"}, "b"),
			ExpectError: regexp.MustCompile(`must list every\s+policy\s+rule`),
		},
		// duplicates are rejected at plan time
		resource.TestStep{
			Config:      config("block", []string{"c", "d", "a", "c"}),
			ExpectError: regexp.MustCompile(`(?i)duplicate\s+list\s+value`),
		},
		// remove every rule
		resource.TestStep{
			Config: proj.Config() + p.Block(project, `rule_ids = []`),
			Check:  p.Check(map[string]any{"rule_ids.#": 0}),
		},
	)
}
