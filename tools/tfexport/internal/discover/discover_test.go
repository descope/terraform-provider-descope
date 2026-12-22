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
		{"id": "R7", "name": "plain api", "type": "api", "dynamicRegistrationSettings": nil},
		{"id": "R8", "name": "odd api", "type": "api", "dynamicRegistrationSettings": map[string]any{"tags": []any{"internal"}}},
	})
	assert.Equal(t, []Instance{
		{Resource: "descope_api_resource", ID: "R1", Name: "open api"},
		{Resource: "descope_mcp_resource", ID: "R2", Name: "old mcp"},
		{Resource: "descope_api_resource", ID: "R7", Name: "plain api"},
	}, instances)
	require.Len(t, warnings, 3)
	for _, w := range warnings {
		assert.True(t, w.Lossy)
	}
	assert.Equal(t, `Skipped descope_api_resource R3 "denied api": its user access is "deny", and only resources that allow all users and clients are supported`, warnings[0].Text)
	assert.Equal(t, `Skipped descope_mcp_resource R4 "policy mcp": its client access is "allowViaPolicy", and only resources that allow all users and clients are supported`, warnings[1].Text)
	assert.Equal(t, `Skipped descope_api_resource R8 "odd api": it has mcp server settings, which only mcp resources support`, warnings[2].Text)
}

func TestInboundAppInstancesSkipGatewayClients(t *testing.T) {
	apps := []map[string]any{
		{"id": "TPA1", "name": "partner", "clientId": "C1"},
		{"id": "TPA2", "name": "Agent Gateway: tools", "clientId": "C2"},
		{"id": "", "name": "broken", "clientId": "C3"},
	}
	assert.Equal(t, []Instance{{Resource: "descope_inbound_app", ID: "TPA1", Name: "partner"}}, inboundAppInstances(apps, []string{"C2"}))
	assert.Len(t, inboundAppInstances(apps, nil), 2)
}
