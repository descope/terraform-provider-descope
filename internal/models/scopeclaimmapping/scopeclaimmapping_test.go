package scopeclaimmapping_test

import (
	"regexp"
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestScopeClaimMapping(t *testing.T) {
	projectID := testacc.ProjectID(t)
	s := testacc.ScopeClaimMapping(t)
	project := `project_id = "` + projectID + `"`

	testacc.Run(t,
		// the same claim targeted twice
		resource.TestStep{
			Config: s.Block(project, `mappings = [{
				scope         = "testacc-billing"
				claims        = { plan = "paid" }
				claim_targets = [{ claim = "plan", tokens = ["idToken"] }, { claim = "plan", tokens = ["accessToken"] }]
			}]`),
			ExpectError: regexp.MustCompile(`"plan"\s+claim\s+more\s+than\s+once`),
		},
		// create with every field
		resource.TestStep{
			Config: s.Block(project, `mappings = [
				{
					scope       = "testacc-profile"
					claims      = { email = "{{user.email}}", plan = "free" }
					description = "Profile claims"
					claim_targets = [
						{ claim = "email", tokens = ["idToken", "userInfo"] },
						{ claim = "plan", tokens = ["accessToken"] },
					]
					add_to_new_applications = true
				},
				{
					scope  = "testacc-billing"
					claims = { plan = "paid" }
				},
			]`),
			Check: s.Check(map[string]any{
				"id":                                 projectID,
				"project_id":                         projectID,
				"mappings.#":                         2,
				"mappings.0.scope":                   "testacc-profile",
				"mappings.0.claims.%":                2,
				"mappings.0.claims.email":            "{{user.email}}",
				"mappings.0.claims.plan":             "free",
				"mappings.0.description":             "Profile claims",
				"mappings.0.claim_targets.#":         2,
				"mappings.0.add_to_new_applications": true,
				"mappings.1.scope":                   "testacc-billing",
				"mappings.1.claims.plan":             "paid",
				"mappings.1.description":             "",
				"mappings.1.claim_targets.#":         0,
				"mappings.1.add_to_new_applications": false,
			}, resource.TestCheckTypeSetElemNestedAttrs(s.Path(), "mappings.0.claim_targets.*", map[string]string{
				"claim":    "plan",
				"tokens.#": "1",
				"tokens.0": "accessToken",
			})),
		},
		// import
		resource.TestStep{
			ResourceName:      s.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(s.Path(), "project_id"),
		},
		// reorder the entries and change every field
		resource.TestStep{
			Config: s.Block(project, `mappings = [
				{
					scope                   = "testacc-billing"
					claims                  = { plan = "trial" }
					description             = "Billing claims"
					claim_targets           = [{ claim = "plan", tokens = ["userInfo"] }]
					add_to_new_applications = true
				},
				{
					scope         = "testacc-profile"
					claims        = { email = "{{user.email}}" }
					description   = "Updated claims"
					claim_targets = [{ claim = "email", tokens = ["accessToken"] }]
				},
			]`),
			Check: s.Check(map[string]any{
				"mappings.#":                         2,
				"mappings.0.scope":                   "testacc-billing",
				"mappings.0.claims.plan":             "trial",
				"mappings.0.description":             "Billing claims",
				"mappings.0.claim_targets.#":         1,
				"mappings.0.add_to_new_applications": true,
				"mappings.1.scope":                   "testacc-profile",
				"mappings.1.claims.%":                1,
				"mappings.1.description":             "Updated claims",
				"mappings.1.claim_targets.#":         1,
				"mappings.1.add_to_new_applications": false,
			}),
		},
		// target a claim with an empty set of tokens
		resource.TestStep{
			Config: s.Block(project, `mappings = [{
				scope         = "testacc-billing"
				claims        = { plan = "trial", email = "{{user.email}}" }
				claim_targets = [{ claim = "plan", tokens = [] }, { claim = "email", tokens = ["idToken"] }]
			}]`),
			Check: s.Check(map[string]any{
				"mappings.#":                 1,
				"mappings.0.claims.%":        2,
				"mappings.0.claim_targets.#": 2,
			}, resource.TestCheckTypeSetElemNestedAttrs(s.Path(), "mappings.0.claim_targets.*", map[string]string{
				"claim":    "plan",
				"tokens.#": "0",
			})),
		},
		// leave out the optional fields of an entry
		resource.TestStep{
			Config: s.Block(project, `mappings = [{ scope = "testacc-billing", claims = { plan = "trial" } }]`),
			Check: s.Check(map[string]any{
				"mappings.#":                         1,
				"mappings.0.scope":                   "testacc-billing",
				"mappings.0.claims.plan":             "trial",
				"mappings.0.description":             "",
				"mappings.0.claim_targets.#":         0,
				"mappings.0.add_to_new_applications": false,
			}),
		},
		// clear the mapping
		resource.TestStep{
			Config: s.Block(project),
			Check:  s.Check(map[string]any{"mappings.#": 0}),
		},
	)
}
