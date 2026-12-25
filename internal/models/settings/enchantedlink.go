package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// descope_enchantedlink_settings is the project-level enchanted link settings singleton (id = project_id).
// The message templates are managed by the descope_email_template and descope_text_template resources and selected here by id.

var EnchantedLinkSettingsSchema = schema.Schema{
	Version:             1,
	MarkdownDescription: "Manages the project-level enchanted link authentication settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          EnchantedLinkSettingsAttributes,
}

var EnchantedLinkSettingsAttributes = map[string]schema.Attribute{
	"id":                         stringattr.Identifier(),
	"project_id":                 stringattr.Required(stringplanmodifier.RequiresReplace()),
	"enable_api_access":          boolattr.Optional(),
	"disabled":                   boolattr.Deprecated(disabledDeprecationMessage),
	"expiration_time":            durationattr.Default("3 minutes", durationattr.MinimumValue("1 minute")),
	"redirect_url":               stringattr.Default("", stringattr.URLValidator),
	"email_connector_id":         stringattr.Default(""),
	"text_connector_id":          stringattr.Default(""),
	"email_template_id":          stringattr.Default(""),
	"external_email_template_id": stringattr.Default(""),
	"text_template_id":           stringattr.Default(""),
}

type EnchantedLinkSettingsModel struct {
	ID                      stringattr.Type `tfsdk:"id"`
	ProjectID               stringattr.Type `tfsdk:"project_id"`
	EnableAPIAccess         boolattr.Type   `tfsdk:"enable_api_access"`
	Disabled                boolattr.Type   `tfsdk:"disabled"`
	ExpirationTime          stringattr.Type `tfsdk:"expiration_time"`
	RedirectURL             stringattr.Type `tfsdk:"redirect_url"`
	EmailConnectorID        stringattr.Type `tfsdk:"email_connector_id"`
	TextConnectorID         stringattr.Type `tfsdk:"text_connector_id"`
	EmailTemplateID         stringattr.Type `tfsdk:"email_template_id"`
	ExternalEmailTemplateID stringattr.Type `tfsdk:"external_email_template_id"`
	TextTemplateID          stringattr.Type `tfsdk:"text_template_id"`
}

func (m *EnchantedLinkSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.Get(m.EnableAPIAccess, data, "enabled")
	durationattr.Get(m.ExpirationTime, data, "expirationTime")
	stringattr.Get(m.RedirectURL, data, "redirectUrl")
	stringattr.Get(m.EmailConnectorID, data, "emailConnectorId")
	stringattr.Get(m.TextConnectorID, data, "textConnectorId")
	stringattr.Get(m.EmailTemplateID, data, "emailTemplateId")
	stringattr.Get(m.ExternalEmailTemplateID, data, "externalEmailTemplateId")
	stringattr.Get(m.TextTemplateID, data, "textTemplateId")
	return data
}

func (m *EnchantedLinkSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.Set(&m.EnableAPIAccess, data, "enabled")
	durationattr.SetDefault(&m.ExpirationTime, data, "expirationTime", "3 minutes")
	stringattr.Set(&m.RedirectURL, data, "redirectUrl")
	stringattr.Set(&m.EmailConnectorID, data, "emailConnectorId")
	stringattr.Set(&m.TextConnectorID, data, "textConnectorId")
	stringattr.Set(&m.EmailTemplateID, data, "emailTemplateId")
	stringattr.Set(&m.ExternalEmailTemplateID, data, "externalEmailTemplateId")
	stringattr.Set(&m.TextTemplateID, data, "textTemplateId")
}

func (m *EnchantedLinkSettingsModel) Validate(h *helpers.Handler) {
	validateAPIAccess(h, m.EnableAPIAccess, m.Disabled)
}

func (m *EnchantedLinkSettingsModel) ModifyPlan(h *helpers.Handler, config, _ *EnchantedLinkSettingsModel) {
	planAPIAccess(h, &m.EnableAPIAccess, config.EnableAPIAccess, config.Disabled, "enchanted link")
}

func (m *EnchantedLinkSettingsModel) UpgradeRawState(state map[string]any) {
	upgradeAPIAccessState(state)
}

func (m *EnchantedLinkSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *EnchantedLinkSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *EnchantedLinkSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
