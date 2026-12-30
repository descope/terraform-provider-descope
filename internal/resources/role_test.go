package resources

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/role"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestRoleUpdateCreatedTime(t *testing.T) {
	const stored = 1700000000
	for name, tc := range map[string]struct {
		planned            intattr.Type
		returned, expected int64
	}{
		"zero with a known plan is read back":    {planned: intattr.Value(stored), returned: 0, expected: stored},
		"zero with an unknown plan is read back": {planned: types.Int64Unknown(), returned: 0, expected: stored},
		"non-zero is recorded":                   {planned: intattr.Value(stored), returned: 1800000000, expected: 1800000000},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/v1/mgmt/role/update":
					_, _ = fmt.Fprintf(w, `{"id":"R1","name":"updated","createdTime":%d}`, tc.returned)
				case "/v1/mgmt/role/search":
					_, _ = fmt.Fprintf(w, `{"roles":[{"id":"R1","name":"updated","createdTime":%d}]}`, stored)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			ctx := context.Background()
			diags := diag.Diagnostics{}
			h := helpers.NewHandler(ctx, &diags)
			r, ok := NewRoleResource().(*baseResource[role.RoleModel, *role.RoleModel])
			require.True(t, ok)

			model := role.RoleModel{Name: stringattr.Value("planned"), Permissions: strsetattr.Value([]string{}), CreatedTime: tc.planned}
			entity, err := r.ops.Update(ctx, infra.NewClient("test", "K...", server.URL), "P...", "R1", model.Values(h))
			require.NoError(t, err)

			model.SetValues(h, entity)
			require.False(t, diags.HasError(), diags)
			require.Equal(t, "updated", model.Name.ValueString())
			require.Equal(t, tc.expected, model.CreatedTime.ValueInt64())
		})
	}
}
