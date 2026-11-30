package apps_test

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/apps"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type appModel interface {
	Values(h *helpers.Handler) map[string]any
	SetValues(h *helpers.Handler, data map[string]any)
}

func nullAppModel(t *testing.T, s schema.Schema, m appModel) {
	ctx := context.Background()
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	values := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	diags := (tfsdk.State{Schema: s, Raw: tftypes.NewValue(objType, values)}).Get(ctx, m)
	require.False(t, diags.HasError(), "%v", diags)
}

func TestAppAssignedRoleIDs(t *testing.T) {
	testCases := []struct {
		name   string
		schema schema.Schema
		model  appModel
	}{
		{"oidc", apps.OIDCAppSchema, &apps.OIDCAppModel{}},
		{"saml", apps.SAMLAppSchema, &apps.SAMLAppModel{}},
		{"wsfed", apps.WSFedAppSchema, &apps.WSFedAppModel{}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			h := helpers.NewHandler(context.Background(), &diags)
			nullAppModel(t, tc.schema, tc.model)

			tc.model.SetValues(h, map[string]any{"id": "app1", "assignedRoleIds": []any{"role1", "role2"}})
			roleIDs, ok := tc.model.Values(h)["assignedRoleIds"].([]string)
			require.True(t, ok)
			assert.ElementsMatch(t, []string{"role1", "role2"}, roleIDs)

			tc.model.SetValues(h, map[string]any{"id": "app1"})
			assert.Equal(t, []string{}, tc.model.Values(h)["assignedRoleIds"])
			require.False(t, diags.HasError(), "%v", diags)
		})
	}
}

func TestAppAssignedRoleIDsAcceptance(t *testing.T) {
	testCases := []struct {
		name   string
		app    func(t *testing.T) *testacc.Resource
		fields []string
	}{
		{"oidc", testacc.OIDCApp, []string{`client_type = "confidential"`}},
		{"saml", testacc.SAMLApp, []string{`manual_configuration = {
			acs_url = "https://sp.example.com/acs"
			entity_id = "sp-entity"
		}`}},
		{"wsfed", testacc.WSFedApp, []string{`realm = "urn:example"`, `reply_url = "https://sp.example.com/wsfed"`}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			projectID := testacc.ProjectID(t)
			a := tc.app(t)
			r1, r2 := testacc.Role(t), testacc.Role(t)
			r2.ID, r2.Name = "test2", r2.Name+"-2"
			project := `project_id = "` + projectID + `"`
			roles := r1.Config(project) + r2.Config(project)
			config := func(s ...string) string {
				return a.Config(append(append([]string{project, `deletion_protection = false`}, tc.fields...), s...)...) + roles
			}

			testacc.Run(t,
				// roles set on create are stored
				resource.TestStep{
					Config: config(`assigned_role_ids = [` + r1.Path() + `.id, ` + r2.Path() + `.id]`),
					Check: resource.ComposeTestCheckFunc(
						a.Check(map[string]any{"assigned_role_ids.#": "2"}),
						resource.TestCheckTypeSetElemAttrPair(a.Path(), "assigned_role_ids.*", r1.Path(), "id"),
						resource.TestCheckTypeSetElemAttrPair(a.Path(), "assigned_role_ids.*", r2.Path(), "id"),
					),
				},
				// an unrelated update keeps the roles
				resource.TestStep{
					Config: config(`description = "updated"`, `assigned_role_ids = [`+r1.Path()+`.id, `+r2.Path()+`.id]`),
					Check:  a.Check(map[string]any{"description": "updated", "assigned_role_ids.#": "2"}),
				},
				// removing a role updates the app
				resource.TestStep{
					Config: config(`assigned_role_ids = [` + r2.Path() + `.id]`),
					Check: resource.ComposeTestCheckFunc(
						a.Check(map[string]any{"assigned_role_ids.#": "1"}),
						resource.TestCheckTypeSetElemAttrPair(a.Path(), "assigned_role_ids.*", r2.Path(), "id"),
					),
				},
				// omitting the attribute clears the roles
				resource.TestStep{
					Config: config(),
					Check:  a.Check(map[string]any{"assigned_role_ids": []string{}}),
				},
				resource.TestStep{
					ResourceName:            a.Path(),
					ImportState:             true,
					ImportStateVerify:       true,
					ImportStateIdFunc:       testacc.GenerateImportStateID(a.Path(), "project_id", "id"),
					ImportStateVerifyIgnore: []string{"deletion_protection"},
				},
			)
		})
	}
}
