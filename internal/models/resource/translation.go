package resource

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var ResourceTranslationAttributes = map[string]schema.Attribute{
	"connector_id":     stringattr.Required(stringattr.NonEmptyValidator, stringattr.StandardLenValidator),
	"source_language":  stringattr.Required(stringattr.NonEmptyValidator, stringattr.StandardLenValidator),
	"target_languages": strsetattr.Required(setvalidator.SizeAtLeast(1)),
}

type ResourceTranslationModel struct {
	ConnectorID     stringattr.Type `tfsdk:"connector_id"`
	SourceLanguage  stringattr.Type `tfsdk:"source_language"`
	TargetLanguages strsetattr.Type `tfsdk:"target_languages"`
}

func (m *ResourceTranslationModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	data["translate"] = true
	stringattr.Get(m.ConnectorID, data, "translateConnectorID")
	stringattr.Get(m.SourceLanguage, data, "translateSourceLang")
	strsetattr.Get(m.TargetLanguages, data, "translateTargetLangs", h)
	return data
}

func (m *ResourceTranslationModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.ConnectorID, data, "translateConnectorID")
	stringattr.Set(&m.SourceLanguage, data, "translateSourceLang")
	strsetattr.Set(&m.TargetLanguages, data, "translateTargetLangs", h)
}
