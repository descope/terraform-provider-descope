package settings_test

import (
	"testing"

	"github.com/descope/terraform-provider-descope/tools/testacc"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestEnchantedLinkSettings(t *testing.T) {
	projectID := testacc.ProjectID(t)
	m := testacc.EnchantedLinkSettings(t)
	testacc.Run(t,
		// defaults only
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"id":                         testacc.AttributeIsSet,
				"project_id":                 testacc.AttributeIsSet,
				"disabled":                   false,
				"expiration_time":            "3 minutes",
				"redirect_url":               "",
				"email_connector_id":         "",
				"external_email_template_id": "",
				"text_connector_id":          "",
				"email_template_id":          "",
				"text_template_id":           "",
			}),
		},
		// update the plain settings fields
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
				expiration_time = "10 minutes"
				redirect_url = "https://example.com/enchantedlink"
			`),
			Check: m.Check(map[string]any{
				"expiration_time": "10 minutes",
				"redirect_url":    "https://example.com/enchantedlink",
			}),
		},
		// removing optional fields reverts them to their defaults
		resource.TestStep{
			Config: m.Block(`
				project_id = "` + projectID + `"
			`),
			Check: m.Check(map[string]any{
				"expiration_time":    "3 minutes",
				"redirect_url":       "",
				"email_connector_id": "",
				"text_connector_id":  "",
				"email_template_id":  "",
				"text_template_id":   "",
			}),
		},
		resource.TestStep{
			ResourceName:      m.Path(),
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: testacc.GenerateImportStateID(m.Path(), "project_id"),
		},
	)
}

func TestEnchantedLinkSettingsTemplates(t *testing.T) {
	projectID := testacc.ProjectID(t)
	c := testacc.NewResource(t, "generic_email_gateway_connector")
	name := testacc.GenerateAlias(t)
	e := testacc.EmailTemplate(t)
	m := testacc.EnchantedLinkSettings(t)
	testacc.Run(t,
		// a custom email connector with an active template selected by reference
		resource.TestStep{
			Config: c.Config(`
				project_id = "`+projectID+`"
				post_url = "https://mail.example.com/send"
			`) + e.Block(`
				depends_on = [`+c.Path()+`]
				project_id = "`+projectID+`"
				method = "enchantedlink"
				name = "`+name+`"
				subject = "Sign in"
				html_body = "Follow the link in this email to sign in"
			`) + m.Block(`
				project_id = "`+projectID+`"
				email_connector_id = `+c.Path()+`.id
				email_template_id = `+e.Path()+`.id
				external_email_template_id = "d-external"
			`),
			Check: m.Check(map[string]any{
				"email_connector_id":         testacc.AttributeIsSet,
				"email_template_id":          testacc.AttributeIsSet,
				"external_email_template_id": "d-external",
				"text_template_id":           "",
			}),
		},
	)
}

func TestEnchantedLinkSettingsTextTemplates(t *testing.T) {
	projectID := testacc.ProjectID(t)
	c := testacc.NewResource(t, "generic_sms_gateway_connector")
	name := testacc.GenerateAlias(t)
	x := testacc.TextTemplate(t)
	m := testacc.EnchantedLinkSettings(t)
	testacc.Run(t,
		// a custom SMS connector with an enchantedlink text template selected by reference
		resource.TestStep{
			Config: c.Config(`
				project_id = "`+projectID+`"
				post_url = "https://sms.example.com/send"
			`) + x.Block(`
				depends_on = [`+c.Path()+`]
				project_id = "`+projectID+`"
				method = "enchantedlink"
				name = "`+name+`"
				body = "Tap the link to sign in"
			`) + m.Block(`
				project_id = "`+projectID+`"
				text_connector_id = `+c.Path()+`.id
				text_template_id = `+x.Path()+`.id
			`),
			Check: m.Check(map[string]any{
				"text_connector_id": testacc.AttributeIsSet,
				"text_template_id":  testacc.AttributeIsSet,
				"email_template_id": "",
			}),
		},
		// removing the selections reverts to the built-in Descope service and System template
		resource.TestStep{
			Config: c.Config(`
				project_id = "`+projectID+`"
				post_url = "https://sms.example.com/send"
			`) + x.Block(`
				depends_on = [`+c.Path()+`]
				project_id = "`+projectID+`"
				method = "enchantedlink"
				name = "`+name+`"
				body = "Tap the link to sign in"
			`) + m.Block(`
				project_id = "`+projectID+`"
			`),
			Check: m.Check(map[string]any{
				"text_connector_id": "",
				"text_template_id":  "",
			}),
		},
	)
}
