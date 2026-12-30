package jwttemplate_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/jwttemplate"
	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTTemplate(t *testing.T) {
	projectID := testacc.ProjectID(t)
	j := testacc.JWTTemplate(t)
	project := `project_id = "` + projectID + `"`

	var templateID string
	captureID := func(s string) error {
		if !strings.HasPrefix(s, "JT") {
			return fmt.Errorf("expected id to have JT prefix, got %s", s)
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

	createStep := resource.TestStep{
		Config: j.Config(project, `type = "user"`, `tags = ["billing", "internal"]`, `omit_custom_claims_from_refresh_token = true`,
			`template = jsonencode({ custom = "value" })`),
		Check: j.Check(map[string]any{
			"id":                                    captureID,
			"project_id":                            projectID,
			"name":                                  j.Name,
			"description":                           "",
			"type":                                  "user",
			"issuer_type":                           "legacy",
			"auth_schema":                           "default",
			"empty_claim_policy":                    "none",
			"auto_tenant_claim":                     false,
			"conformance_issuer":                    false,
			"enforce_issuer":                        false,
			"exclude_permission_claim":              false,
			"override_subject_claim":                false,
			"add_jti_claim":                         false,
			"omit_custom_claims_from_refresh_token": true,
			"tags":                                  []string{"billing", "internal"},
			"template":                              `{"custom":"value"}`,
		}),
	}

	j.Name += "-renamed"
	updateStep := resource.TestStep{
		Config: j.Config(project, `type = "user"`, `description = "updated"`, `auth_schema = "tenantOnly"`,
			`empty_claim_policy = "delete"`, `add_jti_claim = true`, `tags = ["internal", "reporting"]`,
			`omit_custom_claims_from_refresh_token = true`, `template = jsonencode({ custom = "other", extra = 1 })`),
		Check: j.Check(map[string]any{
			"id":                                    sameID,
			"name":                                  j.Name,
			"description":                           "updated",
			"auth_schema":                           "tenantOnly",
			"empty_claim_policy":                    "delete",
			"add_jti_claim":                         true,
			"omit_custom_claims_from_refresh_token": true,
			"tags":                                  []string{"internal", "reporting"},
			"template":                              `{"custom":"other","extra":1}`,
		}),
	}

	flipTypeStep := resource.TestStep{
		Config: j.Config(project, `type = "key"`, `description = "updated"`, `auth_schema = "tenantOnly"`,
			`empty_claim_policy = "delete"`, `add_jti_claim = true`, `tags = ["internal", "reporting"]`,
			`omit_custom_claims_from_refresh_token = true`, `template = jsonencode({ custom = "other", extra = 1 })`),
		Check: j.Check(map[string]any{
			"id":   sameID,
			"type": "key",
		}),
	}

	importStep := resource.TestStep{
		ResourceName:      j.Path(),
		ImportState:       true,
		ImportStateVerify: true,
		ImportStateIdFunc: testacc.GenerateImportStateID(j.Path(), "project_id", "id"),
	}

	resetStep := resource.TestStep{
		Config: j.Config(project, `type = "key"`, `template = jsonencode({ custom = "other", extra = 1 })`),
		Check: j.Check(map[string]any{
			"id":                                    sameID,
			"description":                           "",
			"auth_schema":                           "default",
			"empty_claim_policy":                    "none",
			"add_jti_claim":                         false,
			"omit_custom_claims_from_refresh_token": false,
			"tags":                                  []string{},
		}),
	}

	testacc.RunWithDestroyCheck(t, "descope_jwt_template", createStep, updateStep, flipTypeStep, importStep, resetStep)
}

func TestJWTTemplateTagsAndRefreshTokenClaimsValues(t *testing.T) {
	var diags diag.Diagnostics
	h := helpers.NewHandler(t.Context(), &diags)

	m := &jwttemplate.JWTTemplateModel{}
	m.SetValues(h, map[string]any{"tags": []any{"internal", "billing"}, "omitCustomClaimsFromDSR": true})
	values := m.Values(h)
	assert.Equal(t, []string{"billing", "internal"}, values["tags"])
	assert.Equal(t, true, values["omitCustomClaimsFromDSR"])

	m.SetValues(h, map[string]any{"tags": nil, "omitCustomClaimsFromDSR": false})
	values = m.Values(h)
	assert.Empty(t, values["tags"])
	assert.Equal(t, false, values["omitCustomClaimsFromDSR"])
	require.False(t, diags.HasError())
}

func TestJWTTemplateValidation(t *testing.T) {
	projectID := testacc.ProjectID(t)
	j := testacc.JWTTemplate(t)
	project := `project_id = "` + projectID + `"`

	testacc.Run(t,
		resource.TestStep{
			Config:      j.Config(project, `type = "user"`, `template = jsonencode([1, 2])`),
			ExpectError: regexp.MustCompile(`must be valid JSON`),
		},
		resource.TestStep{
			Config:      j.Config(project, `type = "user"`, `template = "null"`),
			ExpectError: regexp.MustCompile(`must be a JSON object`),
		},
		resource.TestStep{
			Config:      j.Config(project, `type = "user"`, `template = jsonencode({})`, `issuer_type = "federated"`, `conformance_issuer = true`),
			ExpectError: regexp.MustCompile(`cannot be enabled when 'issuer_type'`),
		},
	)
}

// The server returns the template compact, and overwriting the indented state with that would fail the apply as an inconsistent result.
func TestJWTTemplateIndentedConfig(t *testing.T) {
	projectID := testacc.ProjectID(t)
	j := testacc.JWTTemplate(t)
	project := `project_id = "` + projectID + `"`
	indented := "{\n  \"custom\": \"value\"\n}"

	testacc.Run(t,
		resource.TestStep{
			Config: j.Config(project, `type = "user"`, `template = "{\n  \"custom\": \"value\"\n}"`),
			Check:  j.Check(map[string]any{"template": indented}),
		},
		resource.TestStep{
			Config: j.Config(project, `type = "user"`, `template = jsonencode({ custom = "value" })`),
			Check:  j.Check(map[string]any{"template": indented}),
		},
	)
}
