package sessionclassification_test

import (
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestSessionClassification(t *testing.T) {
	projectID := testacc.ProjectID(t)
	s := testacc.SessionClassification(t)
	project := `project_id = "` + projectID + `"`

	testacc.RunWithDestroyCheck(t, "descope_session_classification",
		// create with every attribute set
		resource.TestStep{
			Config: s.Config(project,
				`description = "support staff"`,
				`session_time_limit_rule = "SESSION_TIME_LIMIT_RULE_MIN_OF_TENANTS"`,
				`access_all_tenants = true`,
				`max_concurrent_sessions = 3`,
			),
			Check: s.Check(map[string]any{
				"id":                      s.Name,
				"project_id":              projectID,
				"name":                    s.Name,
				"description":             "support staff",
				"session_time_limit_rule": "SESSION_TIME_LIMIT_RULE_MIN_OF_TENANTS",
				"access_all_tenants":      true,
				"max_concurrent_sessions": 3,
				"created_time":            testacc.AttributeMatchesPattern(`^[1-9]\d+$`),
			}),
		},
		// import
		resource.TestStep{
			ResourceName:      s.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(s.Path(), "project_id", "id"),
		},
		// update every attribute in place
		resource.TestStep{
			Config: s.Config(project,
				`description = "contractors"`,
				`session_time_limit_rule = "SESSION_TIME_LIMIT_RULE_CURRENT_TENANT"`,
				`access_all_tenants = false`,
				`max_concurrent_sessions = 5`,
			),
			Check: s.Check(map[string]any{
				"id":                      s.Name,
				"description":             "contractors",
				"session_time_limit_rule": "SESSION_TIME_LIMIT_RULE_CURRENT_TENANT",
				"access_all_tenants":      false,
				"max_concurrent_sessions": 5,
			}),
		},
		// removing the attributes resets them
		resource.TestStep{
			Config: s.Config(project),
			Check: s.Check(map[string]any{
				"id":                      s.Name,
				"description":             "",
				"session_time_limit_rule": "SESSION_TIME_LIMIT_RULE_UNSPECIFIED",
				"access_all_tenants":      false,
				"max_concurrent_sessions": 0,
			}),
		},
	)
}
