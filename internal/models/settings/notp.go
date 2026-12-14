package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// descope_notp_settings is the project-level NOTP (WhatsApp) settings singleton (id = project_id).

var NOTPSettingsSchema = schema.Schema{
	Version:             1,
	MarkdownDescription: "Manages the project-level NOTP (WhatsApp) authentication settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          NOTPSettingsAttributes,
}

var NOTPSettingsAttributes = map[string]schema.Attribute{
	"id":                             stringattr.Identifier(),
	"project_id":                     stringattr.Required(stringplanmodifier.RequiresReplace()),
	"enable_api_access":              boolattr.Optional(),
	"disabled":                       boolattr.Deprecated(disabledDeprecationMessage),
	"expiration_time":                durationattr.Default("3 minutes", durationattr.MinimumValue("1 minute")),
	"whatsapp_connector_id":          stringattr.Default(""),
	"whatsapp_fallback_connector_id": stringattr.Default(""),
}

type NOTPSettingsModel struct {
	ID                          stringattr.Type `tfsdk:"id"`
	ProjectID                   stringattr.Type `tfsdk:"project_id"`
	EnableAPIAccess             boolattr.Type   `tfsdk:"enable_api_access"`
	Disabled                    boolattr.Type   `tfsdk:"disabled"`
	ExpirationTime              stringattr.Type `tfsdk:"expiration_time"`
	WhatsappConnectorID         stringattr.Type `tfsdk:"whatsapp_connector_id"`
	WhatsappFallbackConnectorID stringattr.Type `tfsdk:"whatsapp_fallback_connector_id"`
}

func (m *NOTPSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.Get(m.EnableAPIAccess, data, "enabled")
	durationattr.Get(m.ExpirationTime, data, "expirationTime")
	stringattr.Get(m.WhatsappConnectorID, data, "whatsappConnectorId")
	stringattr.Get(m.WhatsappFallbackConnectorID, data, "whatsappFallbackConnectorId")
	return data
}

func (m *NOTPSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.Set(&m.EnableAPIAccess, data, "enabled")
	durationattr.SetDefault(&m.ExpirationTime, data, "expirationTime", "3 minutes")
	stringattr.Set(&m.WhatsappConnectorID, data, "whatsappConnectorId")
	stringattr.Set(&m.WhatsappFallbackConnectorID, data, "whatsappFallbackConnectorId")
}

func (m *NOTPSettingsModel) Validate(h *helpers.Handler) {
	validateAPIAccess(h, m.EnableAPIAccess, m.Disabled)
}

func (m *NOTPSettingsModel) ModifyPlan(h *helpers.Handler, config, _ *NOTPSettingsModel) {
	planAPIAccess(h, &m.EnableAPIAccess, config.EnableAPIAccess, config.Disabled, "NOTP (WhatsApp)")
}

func (m *NOTPSettingsModel) UpgradeRawState(state map[string]any) {
	upgradeAPIAccessState(state)
}

func (m *NOTPSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *NOTPSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *NOTPSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
