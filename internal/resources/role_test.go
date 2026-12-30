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
	"github.com/stretchr/testify/require"
)

func TestRoleUpdateCreatedTime(t *testing.T) {
	const planned = 1700000000
	for name, tc := range map[string]struct{ returned, expected int64 }{
		"zero is ignored":      {returned: 0, expected: planned},
		"non-zero is recorded": {returned: 1800000000, expected: 1800000000},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/mgmt/role/update" {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"id":"R1","name":"updated","createdTime":%d}`, tc.returned)
			}))
			defer server.Close()

			ctx := context.Background()
			diags := diag.Diagnostics{}
			h := helpers.NewHandler(ctx, &diags)
			r, ok := NewRoleResource().(*baseResource[role.RoleModel, *role.RoleModel])
			require.True(t, ok)

			model := role.RoleModel{Name: stringattr.Value("planned"), Permissions: strsetattr.Value([]string{}), CreatedTime: intattr.Value(planned)}
			entity, err := r.ops.Update(ctx, infra.NewClient("test", "K...", server.URL), "P...", "R1", model.Values(h))
			require.NoError(t, err)

			model.SetValues(h, entity)
			require.False(t, diags.HasError(), diags)
			require.Equal(t, "updated", model.Name.ValueString())
			require.Equal(t, tc.expected, model.CreatedTime.ValueInt64())
		})
	}
}
