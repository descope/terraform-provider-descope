package apps

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/types/objtype"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var OIDCAppSessionSettingsAttributes = map[string]schema.Attribute{
	"refresh_token_expiration":     durationattr.Required(),
	"session_token_expiration":     durationattr.Required(),
	"key_session_token_expiration": durationattr.Default("0 seconds"),
	"user_template_id":             stringattr.Default(""),
	"key_template_id":              stringattr.Default(""),
}

type OIDCAppSessionSettingsModel struct {
	RefreshTokenExpiration    durationattr.Type `tfsdk:"refresh_token_expiration"`
	SessionTokenExpiration    durationattr.Type `tfsdk:"session_token_expiration"`
	KeySessionTokenExpiration durationattr.Type `tfsdk:"key_session_token_expiration"`
	UserTemplateID            stringattr.Type   `tfsdk:"user_template_id"`
	KeyTemplateID             stringattr.Type   `tfsdk:"key_template_id"`
}

func (m *OIDCAppSessionSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{"enabled": true}
	durationattr.Get(m.RefreshTokenExpiration, data, "refreshTokenExpiration")
	durationattr.Get(m.SessionTokenExpiration, data, "sessionTokenExpiration")
	durationattr.Get(m.KeySessionTokenExpiration, data, "keySessionTokenExpiration")
	stringattr.Get(m.UserTemplateID, data, "userTemplateId")
	stringattr.Get(m.KeyTemplateID, data, "keyTemplateId")
	return data
}

func (m *OIDCAppSessionSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	durationattr.Set(&m.RefreshTokenExpiration, data, "refreshTokenExpiration")
	durationattr.Set(&m.SessionTokenExpiration, data, "sessionTokenExpiration")
	durationattr.SetDefault(&m.KeySessionTokenExpiration, data, "keySessionTokenExpiration", "0 seconds")
	setStringOrEmpty(&m.UserTemplateID, data, "userTemplateId")
	setStringOrEmpty(&m.KeyTemplateID, data, "keyTemplateId")
}

func oidcAppSessionSettingsValues(h *helpers.Handler, data map[string]any, settings objattr.Type[OIDCAppSessionSettingsModel]) {
	if settings.IsNull() {
		data["sessionSettings"] = map[string]any{
			"enabled":                       false,
			"refreshTokenExpirationUnit":    "minutes",
			"sessionTokenExpirationUnit":    "minutes",
			"keySessionTokenExpirationUnit": "minutes",
		}
		return
	}
	objattr.Get(settings, data, "sessionSettings", h)
}

func setOIDCAppSessionSettings(h *helpers.Handler, data map[string]any, settings *objattr.Type[OIDCAppSessionSettingsModel]) {
	values, _ := data["sessionSettings"].(map[string]any)
	if enabled, _ := values["enabled"].(bool); !enabled {
		*settings = objtype.NewNullValue[OIDCAppSessionSettingsModel](h.Ctx)
		return
	}
	objattr.Set(settings, data, "sessionSettings", h, objattr.AlwaysSetAttributeValue)
}
