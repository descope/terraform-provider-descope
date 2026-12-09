package settings_test

import (
	"regexp"
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestPushSettings(t *testing.T) {
	projectID := testacc.ProjectID(t)
	m := testacc.PushSettings(t)
	testacc.Run(t,
		// defaults only
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"id":                   testacc.AttributeIsSet,
				"project_id":           testacc.AttributeIsSet,
				"disabled":             false,
				"apple_connector_id":   "",
				"android_connector_id": "",
			}),
		},
		// disable the method
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				disabled = true
			`),
			Check: m.Check(map[string]any{
				"disabled": true,
			}),
		},
		// removing optional fields reverts them to their defaults
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"disabled": false,
			}),
		},
		// an unknown connector is rejected
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				apple_connector_id = "CI00000000000000000000000000"
			`),
			ExpectError: regexp.MustCompile(`Unknown connector reference in appleConnectorId`),
		},
		resource.TestStep{
			ResourceName:      m.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(m.Path(), "project_id"),
		},
	)
}
