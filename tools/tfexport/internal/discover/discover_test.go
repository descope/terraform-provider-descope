package discover

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceInstances(t *testing.T) {
	gateway := map[string]any{"tags": []any{"gateway"}}
	instances, warnings := resourceInstances([]map[string]any{
		{"id": "R1", "name": "open api", "type": "api", "userAccess": "allow", "clientAccess": "allow"},
		{"id": "R2", "name": "old mcp", "type": "mcp"},
		{"id": "R3", "name": "denied api", "type": "api", "userAccess": "deny", "clientAccess": "allow"},
		{"id": "R4", "name": "policy mcp", "type": "mcp", "userAccess": "", "clientAccess": "allowViaPolicy"},
		{"id": "R5", "name": "gateway mcp", "type": "mcp", "userAccess": "deny", "dynamicRegistrationSettings": gateway},
		{"id": "R6", "name": "other", "type": "unknown"},
	})
	assert.Equal(t, []Instance{
		{Resource: "descope_api_resource", ID: "R1", Name: "open api"},
		{Resource: "descope_mcp_resource", ID: "R2", Name: "old mcp"},
	}, instances)
	require.Len(t, warnings, 2)
	for _, w := range warnings {
		assert.True(t, w.Lossy)
	}
	assert.Equal(t, `Skipped descope_api_resource R3 "denied api": its user access is "deny", and only resources that allow all users and clients are supported`, warnings[0].Text)
	assert.Equal(t, `Skipped descope_mcp_resource R4 "policy mcp": its client access is "allowViaPolicy", and only resources that allow all users and clients are supported`, warnings[1].Text)
}
