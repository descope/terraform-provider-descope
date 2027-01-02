package resource

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var ResourceClientSessionSettingsAttributes = map[string]schema.Attribute{
	"refresh_token_expiration":     durationattr.Default("4 weeks", durationattr.MinimumValue("3 minutes")),
	"session_token_expiration":     durationattr.Default("10 minutes", durationattr.MinimumValue("3 minutes"), durationattr.MaximumValue("30 days")),
	"key_session_token_expiration": durationattr.Default("10 minutes", durationattr.MinimumValue("3 minutes"), durationattr.MaximumValue("30 days")),
	"user_template_id":             stringattr.Default(""),
	"key_template_id":              stringattr.Default(""),
	"enable_inactivity":            boolattr.Default(false),
	"inactivity_time":              durationattr.Default("12 minutes", durationattr.MinimumValue("10 minutes")),
}

var ResourceClientSessionSettingsValidator = objattr.NewValidator[ResourceClientSessionSettingsModel]("must have a valid configuration")

type ResourceClientSessionSettingsModel struct {
	RefreshTokenExpiration    durationattr.Type `tfsdk:"refresh_token_expiration"`
	SessionTokenExpiration    durationattr.Type `tfsdk:"session_token_expiration"`
	KeySessionTokenExpiration durationattr.Type `tfsdk:"key_session_token_expiration"`
	UserTemplateID            stringattr.Type   `tfsdk:"user_template_id"`
	KeyTemplateID             stringattr.Type   `tfsdk:"key_template_id"`
	EnableInactivity          boolattr.Type     `tfsdk:"enable_inactivity"`
	InactivityTime            durationattr.Type `tfsdk:"inactivity_time"`
}

func (m *ResourceClientSessionSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	data["enabled"] = true
	durationattr.Get(m.RefreshTokenExpiration, data, "refreshTokenExpiration")
	durationattr.Get(m.SessionTokenExpiration, data, "sessionTokenExpiration")
	durationattr.Get(m.KeySessionTokenExpiration, data, "keySessionTokenExpiration")
	stringattr.Get(m.UserTemplateID, data, "userTemplateId")
	stringattr.Get(m.KeyTemplateID, data, "keyTemplateId")
	boolattr.Get(m.EnableInactivity, data, "enableInactivity")
	durationattr.Get(m.InactivityTime, data, "inactivityTime")
	return data
}

func (m *ResourceClientSessionSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	durationattr.SetDefault(&m.RefreshTokenExpiration, data, "refreshTokenExpiration", "4 weeks")
	durationattr.SetDefault(&m.SessionTokenExpiration, data, "sessionTokenExpiration", "10 minutes")
	durationattr.SetDefault(&m.KeySessionTokenExpiration, data, "keySessionTokenExpiration", "10 minutes")
	stringattr.SetDefault(&m.UserTemplateID, data, "userTemplateId", "")
	stringattr.SetDefault(&m.KeyTemplateID, data, "keyTemplateId", "")
	boolattr.SetDefault(&m.EnableInactivity, data, "enableInactivity", false)
	durationattr.SetDefault(&m.InactivityTime, data, "inactivityTime", "12 minutes")
}

func (m *ResourceClientSessionSettingsModel) Validate(h *helpers.Handler) {
	session, ok := durationattr.GetSeconds(m.SessionTokenExpiration)
	if !ok {
		return
	}
	if refresh, ok := durationattr.GetSeconds(m.RefreshTokenExpiration); ok && session > refresh {
		h.Invalid("The session_token_expiration value %s cannot be longer than the refresh_token_expiration value %s", m.SessionTokenExpiration.ValueString(), m.RefreshTokenExpiration.ValueString())
	}
}
