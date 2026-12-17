package dynamicregistrationtemplate

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var SessionSettingsAttributes = map[string]schema.Attribute{
	"enabled":                      boolattr.Default(false),
	"refresh_token_expiration":     durationattr.Default("520 weeks"),
	"session_token_expiration":     durationattr.Default("10 minutes"),
	"key_session_token_expiration": durationattr.Default("10 minutes"),
	"user_template_id":             stringattr.Default(""),
	"key_template_id":              stringattr.Default(""),
	"enable_inactivity":            boolattr.Default(false),
	"inactivity_time":              durationattr.Default("24 hours"),
}

var sessionSettingsDefault = &SessionSettingsModel{
	Enabled:                   boolattr.Value(false),
	RefreshTokenExpiration:    durationattr.Value("520 weeks"),
	SessionTokenExpiration:    durationattr.Value("10 minutes"),
	KeySessionTokenExpiration: durationattr.Value("10 minutes"),
	UserTemplateID:            stringattr.Value(""),
	KeyTemplateID:             stringattr.Value(""),
	EnableInactivity:          boolattr.Value(false),
	InactivityTime:            durationattr.Value("24 hours"),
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
	durationattr.SetDefault(&m.RefreshTokenExpiration, data, "refreshTokenExpiration", "520 weeks")
	durationattr.SetDefault(&m.SessionTokenExpiration, data, "sessionTokenExpiration", "10 minutes")
	durationattr.SetDefault(&m.KeySessionTokenExpiration, data, "keySessionTokenExpiration", "10 minutes")
	stringattr.SetDefault(&m.UserTemplateID, data, "userTemplateId", "")
	stringattr.SetDefault(&m.KeyTemplateID, data, "keyTemplateId", "")
	boolattr.SetDefault(&m.EnableInactivity, data, "enableInactivity", false)
	durationattr.SetDefault(&m.InactivityTime, data, "inactivityTime", "24 hours")
}
