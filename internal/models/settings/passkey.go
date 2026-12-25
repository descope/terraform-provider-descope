package settings

import (
	"regexp"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// descope_passkey_settings is the project-level passkey (WebAuthn) settings singleton (id = project_id).

var androidFingerprintValidator = stringvalidator.RegexMatches(
	regexp.MustCompile(`^([0-9A-Fa-f]{2}:){31}[0-9A-Fa-f]{2}$`), "must be a colon-separated SHA-256 hex fingerprint (e.g. AB:CD:EF:...)",
)

var PasskeySettingsSchema = schema.Schema{
	Version:             1,
	MarkdownDescription: "Manages the project-level passkey (WebAuthn) authentication settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          PasskeySettingsAttributes,
}

var PasskeySettingsAttributes = map[string]schema.Attribute{
	"id":                   stringattr.Identifier(),
	"project_id":           stringattr.Required(stringplanmodifier.RequiresReplace()),
	"enable_api_access":    boolattr.Optional(),
	"disabled":             boolattr.Deprecated(disabledDeprecationMessage),
	"display_name":         stringattr.Default("", stringvalidator.LengthAtMost(256)),
	"top_level_domain":     stringattr.Optional(),
	"android_fingerprints": strsetattr.Default(androidFingerprintValidator),
}

type PasskeySettingsModel struct {
	ID                  stringattr.Type `tfsdk:"id"`
	ProjectID           stringattr.Type `tfsdk:"project_id"`
	EnableAPIAccess     boolattr.Type   `tfsdk:"enable_api_access"`
	Disabled            boolattr.Type   `tfsdk:"disabled"`
	DisplayName         stringattr.Type `tfsdk:"display_name"`
	TopLevelDomain      stringattr.Type `tfsdk:"top_level_domain"`
	AndroidFingerprints strsetattr.Type `tfsdk:"android_fingerprints"`
}

func (m *PasskeySettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.Get(m.EnableAPIAccess, data, "enabled")
	stringattr.Get(m.DisplayName, data, "name")
	stringattr.Get(m.TopLevelDomain, data, "relyingPartyId")
	strsetattr.Get(m.AndroidFingerprints, data, "androidFingerprints", h)
	return data
}

func (m *PasskeySettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.Set(&m.EnableAPIAccess, data, "enabled")
	stringattr.Set(&m.DisplayName, data, "name")
	stringattr.Set(&m.TopLevelDomain, data, "relyingPartyId")
	strsetattr.Set(&m.AndroidFingerprints, data, "androidFingerprints", h)
}

func (m *PasskeySettingsModel) Validate(h *helpers.Handler) {
	validateAPIAccess(h, m.EnableAPIAccess, m.Disabled)
}

func (m *PasskeySettingsModel) ModifyPlan(h *helpers.Handler, config, _ *PasskeySettingsModel) {
	planAPIAccess(h, &m.EnableAPIAccess, config.EnableAPIAccess, config.Disabled, "passkey")
}

func (m *PasskeySettingsModel) UpgradeRawState(state map[string]any) {
	upgradeAPIAccessState(state)
}

func (m *PasskeySettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *PasskeySettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *PasskeySettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }
