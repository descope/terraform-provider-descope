package settings_test

import (
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestFamilySettings(t *testing.T) {
	projectID := testacc.ProjectID(t)
	s := testacc.FamilySettings(t)
	testacc.Run(t,
		// create with every attribute set
		resource.TestStep{
			Config: s.Block(`
				project_id = "` + projectID + `"
				enabled = true
				max_family_members = 5
				allow_multiple_families_users = true
			`),
			Check: s.Check(map[string]any{
				"id":                            testacc.AttributeIsSet,
				"project_id":                    projectID,
				"enabled":                       true,
				"max_family_members":            5,
				"allow_multiple_families_users": true,
			}),
		},
		// import while every attribute has a value other than its default
		resource.TestStep{
			ResourceName:      s.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(s.Path(), "project_id"),
		},
		// update the values, with an explicit false
		resource.TestStep{
			Config: s.Block(`
				project_id = "` + projectID + `"
				enabled = true
				max_family_members = 8
				allow_multiple_families_users = false
			`),
			Check: s.Check(map[string]any{
				"enabled":                       true,
				"max_family_members":            8,
				"allow_multiple_families_users": false,
			}),
		},
		// an explicit 0 means no limit
		resource.TestStep{
			Config: s.Block(`
				project_id = "` + projectID + `"
				enabled = true
				max_family_members = 0
			`),
			Check: s.Check(map[string]any{
				"enabled":                       true,
				"max_family_members":            0,
				"allow_multiple_families_users": false,
			}),
		},
		// removing the attributes resets them to their defaults
		resource.TestStep{
			Config: s.Block(`
				project_id = "` + projectID + `"
			`),
			Check: s.Check(map[string]any{
				"enabled":                       false,
				"max_family_members":            10,
				"allow_multiple_families_users": false,
			}),
		},
		// import the defaults to check the reset was stored
		resource.TestStep{
			ResourceName:      s.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(s.Path(), "project_id"),
		},
	)
}
