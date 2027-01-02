package inboundapp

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
	"inactivity_time":              durationattr.Default("12 minutes", durationattr.MinimumValue("10 minutes")),
}

type SessionSettingsModel struct {
	Enabled                   boolattr.Type     `tfsdk:"enabled"`
	RefreshTokenExpiration    durationattr.Type `tfsdk:"refresh_token_expiration"`
	SessionTokenExpiration    durationattr.Type `tfsdk:"session_token_expiration"`
	KeySessionTokenExpiration durationattr.Type `tfsdk:"key_session_token_expiration"`
	UserTemplateId            stringattr.Type   `tfsdk:"user_template_id"`
	KeyTemplateId             stringattr.Type   `tfsdk:"key_template_id"`
	EnableInactivity          boolattr.Type     `tfsdk:"enable_inactivity"`
	InactivityTime            durationattr.Type `tfsdk:"inactivity_time"`
}

func (m *SessionSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	boolattr.Get(m.Enabled, data, "enabled")
	durationattr.Get(m.RefreshTokenExpiration, data, "refreshTokenExpiration")
	durationattr.Get(m.SessionTokenExpiration, data, "sessionTokenExpiration")
	durationattr.Get(m.KeySessionTokenExpiration, data, "keySessionTokenExpiration")
	stringattr.Get(m.UserTemplateId, data, "userTemplateId")
	stringattr.Get(m.KeyTemplateId, data, "keyTemplateId")
	boolattr.Get(m.EnableInactivity, data, "enableInactivity")
	durationattr.Get(m.InactivityTime, data, "inactivityTime")
	return data
}

func (m *SessionSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	boolattr.SetDefault(&m.Enabled, data, "enabled", false) // omitted by the backend when false, and Set would leave a null that never matches the schema default
	durationattr.SetDefault(&m.RefreshTokenExpiration, data, "refreshTokenExpiration", "520 weeks")
	durationattr.SetDefault(&m.SessionTokenExpiration, data, "sessionTokenExpiration", "10 minutes")
	durationattr.SetDefault(&m.KeySessionTokenExpiration, data, "keySessionTokenExpiration", "10 minutes")
	stringattr.SetDefault(&m.UserTemplateId, data, "userTemplateId", "") // omitted by the backend when unset, and Set would leave a null that never matches the schema default
	stringattr.SetDefault(&m.KeyTemplateId, data, "keyTemplateId", "")   // same, omitted when no key template is set
	boolattr.SetDefault(&m.EnableInactivity, data, "enableInactivity", false)
	durationattr.SetDefault(&m.InactivityTime, data, "inactivityTime", "12 minutes")
}
