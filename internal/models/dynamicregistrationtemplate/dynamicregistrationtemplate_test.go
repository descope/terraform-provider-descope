package dynamicregistrationtemplate_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/dynamicregistrationtemplate"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDynamicRegistrationTemplate(t *testing.T) {
	projectID := testacc.ProjectID(t)
	d := testacc.DynamicRegistrationTemplate(t)
	project := `project_id = "` + projectID + `"`

	var templateID, createdTime string
	captureID := func(s string) error {
		if s == "" {
			return fmt.Errorf("expected a non-empty id")
		}
		templateID = s
		return nil
	}
	sameID := func(s string) error {
		if s != templateID {
			return fmt.Errorf("expected id to be preserved as %s, got %s", templateID, s)
		}
		return nil
	}
	captureCreatedTime := func(s string) error {
		if err := testacc.AttributeMatchesPattern(`^[1-9][0-9]*$`)(s); err != nil {
			return err
		}
		createdTime = s
		return nil
	}
	sameCreatedTime := func(s string) error {
		if s != createdTime {
			return fmt.Errorf("expected created_time to be preserved as %s, got %s", createdTime, s)
		}
		return nil
	}

	createStep := resource.TestStep{
		Config: d.Config(project),
		Check: d.Check(map[string]any{
			"id":                               captureID,
			"project_id":                       projectID,
			"name":                             d.Name,
			"description":                      "",
			"login_page_url":                   "",
			"skip_consent_screen":              false,
			"force_add_all_authorization_info": false,
			"tags":                             []string{},
			"fallback_client_logo":             "",
			"created_time":                     captureCreatedTime,
		}),
	}

	d.Name += "-renamed"
	updateStep := resource.TestStep{
		Config: d.Config(project,
			`description = "updated"`,
			`login_page_url = "https://example.com/login"`,
			`skip_consent_screen = true`,
			`force_add_all_authorization_info = true`,
			`tags = ["foo", "bar"]`,
			`fallback_client_logo = "https://example.com/logo.png"`,
			`session_settings = {
				enabled = true
				refresh_token_expiration = "4 weeks"
				session_token_expiration = "20 minutes"
				key_session_token_expiration = "30 minutes"
				enable_inactivity = true
				inactivity_time = "45 minutes"
			}`,
		),
		Check: d.Check(map[string]any{
			"id":                               sameID,
			"name":                             d.Name,
			"description":                      "updated",
			"login_page_url":                   "https://example.com/login",
			"skip_consent_screen":              true,
			"force_add_all_authorization_info": true,
			"tags":                             []string{"foo", "bar"},
			"fallback_client_logo":             "https://example.com/logo.png",
			"created_time":                     sameCreatedTime,
			"session_settings.enabled":         "true",
			"session_settings.refresh_token_expiration":     "4 weeks",
			"session_settings.session_token_expiration":     "20 minutes",
			"session_settings.key_session_token_expiration": "30 minutes",
			"session_settings.user_template_id":             "",
			"session_settings.key_template_id":              "",
			"session_settings.enable_inactivity":            "true",
			"session_settings.inactivity_time":              "45 minutes",
		}),
	}

	importStep := resource.TestStep{
		ResourceName:      d.Path(),
		ImportState:       true,
		ImportStateVerify: true,
		ImportStateIdFunc: testacc.GenerateImportStateID(d.Path(), "project_id", "id"),
	}

	testacc.RunWithDestroyCheck(t, "descope_dynamic_registration_template", createStep, updateStep, importStep)
}

func TestDynamicRegistrationTemplateCreatedTime(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	for _, value := range []any{"1700000000123", float64(1700000000123)} {
		m := newModel(t)
		m.SetValues(h, map[string]any{"id": "T1", "name": "n", "createdTime": value})
		if m.CreatedTime.ValueInt64() != 1700000000123 {
			t.Errorf("expected created time %v of type %T to be read as 1700000000123, got %v", value, value, m.CreatedTime)
		}
	}
}

func newModel(t *testing.T) *dynamicregistrationtemplate.DynamicRegistrationTemplateModel {
	ctx := context.Background()
	objType, ok := dynamicregistrationtemplate.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("expected the dynamic registration template schema to be an object")
	}
	values := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	m := &dynamicregistrationtemplate.DynamicRegistrationTemplateModel{}
	if diags := (tfsdk.Plan{Schema: dynamicregistrationtemplate.Schema, Raw: tftypes.NewValue(objType, values)}).Get(ctx, m); diags.HasError() {
		t.Fatalf("failed to build the dynamic registration template model: %v", diags)
	}
	return m
}
