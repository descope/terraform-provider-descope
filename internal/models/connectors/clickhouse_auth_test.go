package connectors_test

import (
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestClickHouseConnectorAPIKeyAuth(t *testing.T) {
	projectID := testacc.ProjectID(t)
	c := testacc.NewResource(t, "clickhouse_connector")
	testacc.RunWithDestroyCheck(t, "descope_clickhouse_connector",
		// api key auth is accepted when the attributes for password auth are left out
		resource.TestStep{
			Config: c.Config(`
				project_id = "` + projectID + `"
				auth_type = "apiKey"
				query_endpoint_id = "endpoint"
				api_key_id = "keyid"
				api_key_secret = "keysecret"
			`),
			Check: c.Check(map[string]any{
				"id":                testacc.AttributeIsSet,
				"auth_type":         "apiKey",
				"query_endpoint_id": "endpoint",
				"api_key_id":        "keyid",
				"api_key_secret":    "keysecret",
			}),
		},
	)
}
