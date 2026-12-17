package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// descope_password_settings is the project-level password settings singleton (id = project_id).
// The password reset email templates are managed by the descope_email_template resource and selected here by id.

var PasswordSettingsSchema = schema.Schema{
	Version:             1,
	MarkdownDescription: "Manages the project-level password authentication settings. This is a singleton resource, and its id is always the project ID.",
	Attributes:          PasswordSettingsAttributes,
}

var PasswordSettingsAttributes = map[string]schema.Attribute{
	"id":                         stringattr.Identifier(),
	"project_id":                 stringattr.Required(stringplanmodifier.RequiresReplace()),
	"enable_api_access":          boolattr.Optional(),
	"disabled":                   boolattr.Deprecated(disabledDeprecationMessage),
	"min_length":                 intattr.Default(8, int64validator.Between(4, 64)),
	"lowercase":                  boolattr.Default(true),
	"uppercase":                  boolattr.Default(true),
	"number":                     boolattr.Default(true),
	"non_alphanumeric":           boolattr.Default(true),
	"any_letter":                 boolattr.Default(false),
	"disallowed_characters":      stringattr.Default(""),
	"disallow_email_match":       boolattr.Default(false),
	"expiration":                 boolattr.Default(false),
	"expiration_weeks":           intattr.Default(20, int64validator.Between(1, 999)),
	"reuse":                      boolattr.Default(false),
	"reuse_amount":               intattr.Default(10, int64validator.Between(1, 50)),
	"lock":                       boolattr.Default(false),
	"lock_attempts":              intattr.Default(5, int64validator.Between(2, 10)),
	"temporary_lock":             boolattr.Default(false),
	"temporary_lock_attempts":    intattr.Default(3, int64validator.Between(1, 10)),
	"temporary_lock_duration":    durationattr.Default("5 minutes", durationattr.MinimumValue("1 minute"), durationattr.MaximumValue("24 hours"), durationattr.WholeMinutes()),
	"enforce_strength":           stringattr.Default("none", stringvalidator.OneOf("none", "very_weak", "weak", "average", "strong", "very_strong")),
	"mask_errors":                boolattr.Default(true),
	"email_connector_id":         stringattr.Default(""),
	"email_template_id":          stringattr.Default(""),
	"external_email_template_id": stringattr.Default(""),
	"role_policies":              listattr.Default[PasswordRolePolicyModel](PasswordRolePolicyAttributes, listvalidator.SizeAtMost(50)),
}

type PasswordSettingsModel struct {
	ID                      stringattr.Type                        `tfsdk:"id"`
	ProjectID               stringattr.Type                        `tfsdk:"project_id"`
	EnableAPIAccess         boolattr.Type                          `tfsdk:"enable_api_access"`
	Disabled                boolattr.Type                          `tfsdk:"disabled"`
	MinLength               intattr.Type                           `tfsdk:"min_length"`
	Lowercase               boolattr.Type                          `tfsdk:"lowercase"`
	Uppercase               boolattr.Type                          `tfsdk:"uppercase"`
	Number                  boolattr.Type                          `tfsdk:"number"`
	NonAlphanumeric         boolattr.Type                          `tfsdk:"non_alphanumeric"`
	AnyLetter               boolattr.Type                          `tfsdk:"any_letter"`
	DisallowedCharacters    stringattr.Type                        `tfsdk:"disallowed_characters"`
	DisallowEmailMatch      boolattr.Type                          `tfsdk:"disallow_email_match"`
	Expiration              boolattr.Type                          `tfsdk:"expiration"`
	ExpirationWeeks         intattr.Type                           `tfsdk:"expiration_weeks"`
	Reuse                   boolattr.Type                          `tfsdk:"reuse"`
	ReuseAmount             intattr.Type                           `tfsdk:"reuse_amount"`
	Lock                    boolattr.Type                          `tfsdk:"lock"`
	LockAttempts            intattr.Type                           `tfsdk:"lock_attempts"`
	TemporaryLock           boolattr.Type                          `tfsdk:"temporary_lock"`
	TemporaryLockAttempts   intattr.Type                           `tfsdk:"temporary_lock_attempts"`
	TemporaryLockDuration   durationattr.Type                      `tfsdk:"temporary_lock_duration"`
	EnforceStrength         stringattr.Type                        `tfsdk:"enforce_strength"`
	MaskErrors              boolattr.Type                          `tfsdk:"mask_errors"`
	EmailConnectorID        stringattr.Type                        `tfsdk:"email_connector_id"`
	EmailTemplateID         stringattr.Type                        `tfsdk:"email_template_id"`
	ExternalEmailTemplateID stringattr.Type                        `tfsdk:"external_email_template_id"`
	RolePolicies            listattr.Type[PasswordRolePolicyModel] `tfsdk:"role_policies"`
}

func (m *PasswordSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.Get(m.EnableAPIAccess, data, "enabled")
	intattr.Get(m.MinLength, data, "minLength")
	boolattr.Get(m.Lowercase, data, "lowercase")
	boolattr.Get(m.Uppercase, data, "uppercase")
	boolattr.Get(m.Number, data, "number")
	boolattr.Get(m.NonAlphanumeric, data, "nonAlphanumeric")
	boolattr.Get(m.AnyLetter, data, "anyLetter")
	stringattr.Get(m.DisallowedCharacters, data, "disallowedCharacters")
	boolattr.Get(m.DisallowEmailMatch, data, "disallowEmailMatch")
	boolattr.Get(m.Expiration, data, "expiration")
	intattr.Get(m.ExpirationWeeks, data, "expirationWeeks")
	boolattr.Get(m.Reuse, data, "reuse")
	intattr.Get(m.ReuseAmount, data, "reuseAmount")
	boolattr.Get(m.Lock, data, "lock")
	intattr.Get(m.LockAttempts, data, "lockAttempts")
	boolattr.Get(m.TemporaryLock, data, "tempLock")
	intattr.Get(m.TemporaryLockAttempts, data, "tempLockAttempts")
	durationattr.GetMinutes(m.TemporaryLockDuration, data, "tempLockDuration")
	if m.EnforceStrength.ValueString() == "none" {
		data["enablePasswordStrength"] = false
		data["passwordStrengthScore"] = 0
	} else {
		data["enablePasswordStrength"] = true
		data["passwordStrengthScore"] = strengthScoreFromString(m.EnforceStrength.ValueString())
	}
	boolattr.Get(m.MaskErrors, data, "maskError")
	stringattr.Get(m.EmailConnectorID, data, "emailConnectorId")
	stringattr.Get(m.EmailTemplateID, data, "emailTemplateId")
	stringattr.Get(m.ExternalEmailTemplateID, data, "externalEmailTemplateId")
	listattr.Get(m.RolePolicies, data, "rolePolicies", h)
	return data
}

func (m *PasswordSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.Set(&m.EnableAPIAccess, data, "enabled")
	intattr.Set(&m.MinLength, data, "minLength")
	boolattr.Set(&m.Lowercase, data, "lowercase")
	boolattr.Set(&m.Uppercase, data, "uppercase")
	boolattr.Set(&m.Number, data, "number")
	boolattr.Set(&m.NonAlphanumeric, data, "nonAlphanumeric")
	boolattr.Set(&m.AnyLetter, data, "anyLetter")
	stringattr.Set(&m.DisallowedCharacters, data, "disallowedCharacters")
	boolattr.Set(&m.DisallowEmailMatch, data, "disallowEmailMatch")
	boolattr.Set(&m.Expiration, data, "expiration")
	intattr.Set(&m.ExpirationWeeks, data, "expirationWeeks")
	boolattr.Set(&m.Reuse, data, "reuse")
	intattr.Set(&m.ReuseAmount, data, "reuseAmount")
	boolattr.Set(&m.Lock, data, "lock")
	intattr.Set(&m.LockAttempts, data, "lockAttempts")
	boolattr.Set(&m.TemporaryLock, data, "tempLock")
	intattr.Set(&m.TemporaryLockAttempts, data, "tempLockAttempts")
	durationattr.SetMinutesDefault(&m.TemporaryLockDuration, data, "tempLockDuration", "5 minutes")
	if enabled, _ := data["enablePasswordStrength"].(bool); !enabled {
		m.EnforceStrength = stringattr.Value("none")
	} else {
		score, _ := data["passwordStrengthScore"].(float64)
		m.EnforceStrength = stringattr.Value(strengthStringFromScore(int(score)))
	}
	boolattr.Set(&m.MaskErrors, data, "maskError")
	stringattr.Set(&m.EmailConnectorID, data, "emailConnectorId")
	stringattr.Set(&m.EmailTemplateID, data, "emailTemplateId")
	stringattr.Set(&m.ExternalEmailTemplateID, data, "externalEmailTemplateId")
	listattr.Set(&m.RolePolicies, data, "rolePolicies", h)
}

func (m *PasswordSettingsModel) Validate(h *helpers.Handler) {
	validateAPIAccess(h, m.EnableAPIAccess, m.Disabled)
}

func (m *PasswordSettingsModel) ModifyPlan(h *helpers.Handler, config, _ *PasswordSettingsModel) {
	planAPIAccess(h, &m.EnableAPIAccess, config.EnableAPIAccess, config.Disabled, "password")
}

func (m *PasswordSettingsModel) UpgradeRawState(state map[string]any) {
	upgradeAPIAccessState(state)
}

func (m *PasswordSettingsModel) GetID() stringattr.Type        { return m.ID }
func (m *PasswordSettingsModel) SetID(id stringattr.Type)      { m.ID = id }
func (m *PasswordSettingsModel) GetProjectID() stringattr.Type { return m.ProjectID }

var PasswordRolePolicyAttributes = map[string]schema.Attribute{
	"roles":                 strsetattr.Required(setvalidator.SizeBetween(1, 100), stringvalidator.LengthBetween(1, 100)),
	"min_length":            intattr.Default(0, int64validator.Between(0, 64)),
	"lowercase":             boolattr.Default(false),
	"uppercase":             boolattr.Default(false),
	"number":                boolattr.Default(false),
	"non_alphanumeric":      boolattr.Default(false),
	"any_letter":            boolattr.Default(false),
	"disallowed_characters": stringattr.Default("", stringvalidator.LengthAtMost(1024)),
	"disallow_email_match":  boolattr.Default(false),
	"enforce_strength":      stringattr.Default("none", stringvalidator.OneOf("none", "very_weak", "weak", "average", "strong", "very_strong")),
}

type PasswordRolePolicyModel struct {
	Roles                strsetattr.Type `tfsdk:"roles"`
	MinLength            intattr.Type    `tfsdk:"min_length"`
	Lowercase            boolattr.Type   `tfsdk:"lowercase"`
	Uppercase            boolattr.Type   `tfsdk:"uppercase"`
	Number               boolattr.Type   `tfsdk:"number"`
	NonAlphanumeric      boolattr.Type   `tfsdk:"non_alphanumeric"`
	AnyLetter            boolattr.Type   `tfsdk:"any_letter"`
	DisallowedCharacters stringattr.Type `tfsdk:"disallowed_characters"`
	DisallowEmailMatch   boolattr.Type   `tfsdk:"disallow_email_match"`
	EnforceStrength      stringattr.Type `tfsdk:"enforce_strength"`
}

func (m *PasswordRolePolicyModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	strsetattr.Get(m.Roles, data, "roleNames", h)
	intattr.Get(m.MinLength, data, "minLength")
	boolattr.Get(m.Lowercase, data, "lowercase")
	boolattr.Get(m.Uppercase, data, "uppercase")
	boolattr.Get(m.Number, data, "number")
	boolattr.Get(m.NonAlphanumeric, data, "nonAlphanumeric")
	boolattr.Get(m.AnyLetter, data, "anyLetter")
	stringattr.Get(m.DisallowedCharacters, data, "disallowedCharacters")
	boolattr.Get(m.DisallowEmailMatch, data, "disallowEmailMatch")
	if m.EnforceStrength.ValueString() == "none" {
		data["enablePasswordStrength"] = false
		data["passwordStrengthScore"] = 0
	} else {
		data["enablePasswordStrength"] = true
		data["passwordStrengthScore"] = strengthScoreFromString(m.EnforceStrength.ValueString())
	}
	return data
}

func (m *PasswordRolePolicyModel) SetValues(h *helpers.Handler, data map[string]any) {
	*m = PasswordRolePolicyModel{}
	strsetattr.Set(&m.Roles, data, "roleNames", h)
	intattr.SetDefault(&m.MinLength, data, "minLength", 0)
	boolattr.SetDefault(&m.Lowercase, data, "lowercase", false)
	boolattr.SetDefault(&m.Uppercase, data, "uppercase", false)
	boolattr.SetDefault(&m.Number, data, "number", false)
	boolattr.SetDefault(&m.NonAlphanumeric, data, "nonAlphanumeric", false)
	boolattr.SetDefault(&m.AnyLetter, data, "anyLetter", false)
	stringattr.SetDefault(&m.DisallowedCharacters, data, "disallowedCharacters", "")
	boolattr.SetDefault(&m.DisallowEmailMatch, data, "disallowEmailMatch", false)
	if enabled, _ := data["enablePasswordStrength"].(bool); !enabled {
		m.EnforceStrength = stringattr.Value("none")
	} else {
		score, _ := data["passwordStrengthScore"].(float64)
		m.EnforceStrength = stringattr.Value(strengthStringFromScore(int(score)))
	}
}

var strengthLevels = map[string]int{
	"very_weak":   0,
	"weak":        1,
	"average":     2,
	"strong":      3,
	"very_strong": 4,
}

func strengthScoreFromString(s string) int {
	return strengthLevels[s]
}

func strengthStringFromScore(n int) string {
	for name, score := range strengthLevels {
		if score == n {
			return name
		}
	}
	return "none"
}
