package resource

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/durationattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var ResourceKeySessionSettingsAttributes = map[string]schema.Attribute{
	"key_template_id":              stringattr.Default(""),
	"key_session_token_expiration": durationattr.Nullable(durationattr.MinimumValue("3 minutes"), durationattr.MaximumValue("30 days")),
}

type ResourceKeySessionSettingsModel struct {
	KeyTemplateID             stringattr.Type   `tfsdk:"key_template_id"`
	KeySessionTokenExpiration durationattr.Type `tfsdk:"key_session_token_expiration"`
}

func (m *ResourceKeySessionSettingsModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	data["enabled"] = true
	stringattr.Get(m.KeyTemplateID, data, "keyTemplateId")
	durationattr.Get(m.KeySessionTokenExpiration, data, "keySessionTokenExpiration")
	return data
}

func (m *ResourceKeySessionSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.SetDefault(&m.KeyTemplateID, data, "keyTemplateId", "")
	durationattr.SetNullable(&m.KeySessionTokenExpiration, data, "keySessionTokenExpiration")
}
