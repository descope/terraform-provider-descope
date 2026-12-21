package resources

import (
	"testing"

	"github.com/descope/go-sdk/descope"
	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/stretchr/testify/require"
)

func TestCheckResourceManageable(t *testing.T) {
	tagged := func(tags ...any) map[string]any {
		return map[string]any{"dynamicRegistrationSettings": map[string]any{"tags": tags}}
	}
	require.NoError(t, checkResourceManageable(map[string]any{}, "mcp", "R1"))
	require.NoError(t, checkResourceManageable(map[string]any{"userAccess": "allow", "clientAccess": ""}, "api", "R1"))
	require.NoError(t, checkResourceManageable(tagged("internal"), "mcp", "R1"))
	require.NoError(t, checkResourceManageable(map[string]any{"dynamicRegistrationSettings": nil}, "api", "R1"))
	require.ErrorContains(t, checkResourceManageable(map[string]any{"userAccess": "deny"}, "api", "R1"), `the resource with id R1 cannot be managed because its user access is "deny"`)
	require.ErrorContains(t, checkResourceManageable(map[string]any{"clientAccess": "allowViaPolicy"}, "mcp", "R1"), `its client access is "allowViaPolicy"`)
	require.ErrorContains(t, checkResourceManageable(tagged("internal", "gateway"), "mcp", "R1"), "the resource with id R1 cannot be managed because it belongs to an agent gateway")
	require.ErrorContains(t, checkResourceManageable(tagged("internal"), "api", "R1"), "the resource with id R1 cannot be managed because it is an api resource with mcp server settings")
}

func TestResourceUpdateError(t *testing.T) {
	require.NoError(t, resourceUpdateError(nil, "R1"))
	other := &descope.Error{Code: "E011001", Description: "bad request"}
	require.Equal(t, error(other), resourceUpdateError(other, "R1"))
	stale := resourceUpdateError(&descope.Error{Code: resourceNotFoundCode, Description: "Resource not found"}, "R1")
	require.ErrorContains(t, stale, "the resource with id R1 was changed by another client during the update")
	require.NotErrorIs(t, stale, infra.ErrNotFound)
}
