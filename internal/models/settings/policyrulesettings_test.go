package settings_test

import (
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestPolicyRuleSettings(t *testing.T) {
	proj := testacc.Project(t)
	project := `project_id = ` + proj.Path() + `.id`
	s := testacc.PolicyRuleSettings(t)
	testacc.Run(t,
		// block requests that no rule matches
		resource.TestStep{
			Config: proj.Config() + s.Block(project, `default_action = "block"`),
			Check:  resource.ComposeTestCheckFunc(s.Check(map[string]any{"default_action": "block"}), resource.TestCheckResourceAttrPair(s.Path(), "id", proj.Path(), "id")),
		},
		// import
		resource.TestStep{
			ResourceName:      s.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(s.Path(), "project_id"),
		},
		// allow them instead
		resource.TestStep{
			Config: proj.Config() + s.Block(project, `default_action = "allow"`),
			Check:  s.Check(map[string]any{"default_action": "allow"}),
		},
	)
}
