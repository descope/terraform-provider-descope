package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// descope_totp_settings is the project-level TOTP (authenticator app) settings singleton (id = project_id).

var TOTPSettingsSchema = schema.Schema{
	Version:             1,
	MarkdownDescription: "Manages the project-level TOTP (authenticator app) authentication settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          TOTPSettingsAttributes,
}

var TOTPSettingsAttributes = map[string]schema.Attribute{
	"id":                stringattr.Identifier(),
	"project_id":        stringattr.Required(stringplanmodifier.RequiresReplace()),
	"enable_api_access": boolattr.Optional(),
	"disabled":          boolattr.Deprecated(disabledDeprecationMessage),
	"service_label":     stringattr.Default(""),
	"account_label":     stringattr.Default(""),
}

type TOTPSettingsModel struct {
	ID              stringattr.Type `tfsdk:"id"`
	ProjectID       stringattr.Type `tfsdk:"project_id"`
	EnableAPIAccess boolattr.Type   `tfsdk:"enable_api_access"`
	Disabled        boolattr.Type   `tfsdk:"disabled"`
	ServiceLabel    stringattr.Type `tfsdk:"service_label"`
	AccountLabel    stringattr.Type `tfsdk:"account_label"`
}

func (m *TOTPSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.Get(m.EnableAPIAccess, data, "enabled")
	stringattr.Get(m.ServiceLabel, data, "issuerLabelTemplate")
	stringattr.Get(m.AccountLabel, data, "accountNameTemplate")
	return data
}

func (m *TOTPSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.Set(&m.EnableAPIAccess, data, "enabled")
	stringattr.Set(&m.ServiceLabel, data, "issuerLabelTemplate")
	stringattr.Set(&m.AccountLabel, data, "accountNameTemplate")
}

func (m *TOTPSettingsModel) Validate(h *helpers.Handler) {
	validateAPIAccess(h, m.EnableAPIAccess, m.Disabled)
}

func (m *TOTPSettingsModel) ModifyPlan(h *helpers.Handler, config, _ *TOTPSettingsModel) {
	planAPIAccess(h, &m.EnableAPIAccess, config.EnableAPIAccess, config.Disabled, "TOTP")
}

func (m *TOTPSettingsModel) UpgradeRawState(state map[string]any) {
	upgradeAPIAccessState(state)
}

func (m *TOTPSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *TOTPSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *TOTPSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
