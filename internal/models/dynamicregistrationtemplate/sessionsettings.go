package dynamicregistrationtemplate

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

const noDuration = "0 seconds"

var SessionSettingsValidator = objattr.NewValidator[SessionSettingsModel]("must have valid session durations")

var SessionSettingsAttributes = map[string]schema.Attribute{
	"enabled":                      boolattr.Default(false),
	"refresh_token_expiration":     durationattr.Default(noDuration),
	"session_token_expiration":     durationattr.Default(noDuration),
	"key_session_token_expiration": durationattr.Default(noDuration),
	"user_template_id":             stringattr.Default(""),
	"key_template_id":              stringattr.Default(""),
	"enable_inactivity":            boolattr.Default(false),
	"inactivity_time":              durationattr.Default(noDuration),
}

var sessionSettingsDefault = &SessionSettingsModel{
	Enabled:                   boolattr.Value(false),
	RefreshTokenExpiration:    durationattr.Value(noDuration),
	SessionTokenExpiration:    durationattr.Value(noDuration),
	KeySessionTokenExpiration: durationattr.Value(noDuration),
	UserTemplateID:            stringattr.Value(""),
	KeyTemplateID:             stringattr.Value(""),
	EnableInactivity:          boolattr.Value(false),
	InactivityTime:            durationattr.Value(noDuration),
}

type SessionSettingsModel struct {
	Enabled                   boolattr.Type     `tfsdk:"enabled"`
	RefreshTokenExpiration    durationattr.Type `tfsdk:"refresh_token_expiration"`
	SessionTokenExpiration    durationattr.Type `tfsdk:"session_token_expiration"`
	KeySessionTokenExpiration durationattr.Type `tfsdk:"key_session_token_expiration"`
	UserTemplateID            stringattr.Type   `tfsdk:"user_template_id"`
	KeyTemplateID             stringattr.Type   `tfsdk:"key_template_id"`
	EnableInactivity          boolattr.Type     `tfsdk:"enable_inactivity"`
	InactivityTime            durationattr.Type `tfsdk:"inactivity_time"`
}

func (m *SessionSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.Get(m.Enabled, data, "enabled")
	durationattr.Get(m.RefreshTokenExpiration, data, "refreshTokenExpiration")
	durationattr.Get(m.SessionTokenExpiration, data, "sessionTokenExpiration")
	durationattr.Get(m.KeySessionTokenExpiration, data, "keySessionTokenExpiration")
	stringattr.Get(m.UserTemplateID, data, "userTemplateId")
	stringattr.Get(m.KeyTemplateID, data, "keyTemplateId")
	boolattr.Get(m.EnableInactivity, data, "enableInactivity")
	durationattr.Get(m.InactivityTime, data, "inactivityTime")
	return data
}

func (m *SessionSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.SetDefault(&m.Enabled, data, "enabled", false)
	durationattr.SetDefault(&m.RefreshTokenExpiration, data, "refreshTokenExpiration", noDuration)
	durationattr.SetDefault(&m.SessionTokenExpiration, data, "sessionTokenExpiration", noDuration)
	durationattr.SetDefault(&m.KeySessionTokenExpiration, data, "keySessionTokenExpiration", noDuration)
	stringattr.SetDefault(&m.UserTemplateID, data, "userTemplateId", "")
	stringattr.SetDefault(&m.KeyTemplateID, data, "keyTemplateId", "")
	boolattr.SetDefault(&m.EnableInactivity, data, "enableInactivity", false)
	durationattr.SetDefault(&m.InactivityTime, data, "inactivityTime", noDuration)
}

func (m *SessionSettingsModel) Validate(h *helpers.Handler) {
	if helpers.HasUnknownValues(m.Enabled) || !m.Enabled.ValueBool() {
		return
	}
	if seconds, ok := durationattr.GetSeconds(m.SessionTokenExpiration); ok && seconds != 0 && (seconds < 3*60 || seconds > 30*24*60*60) {
		h.Invalid("The session_token_expiration attribute must be between 3 minutes and 30 days, or 0 seconds to use the project's session token expiration")
	}
	if !helpers.HasUnknownValues(m.EnableInactivity, m.InactivityTime) && m.EnableInactivity.ValueBool() {
		if seconds, ok := durationattr.GetSeconds(m.InactivityTime); ok && seconds == 0 {
			h.Invalid("The inactivity_time attribute must be set when enable_inactivity is true")
		}
	}
}
