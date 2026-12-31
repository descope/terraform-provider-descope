package apps

import (
	"regexp"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/jsonattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var appIDValidator = stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9\-_]{1,30}$`), "must be 1 to 30 alphanumeric, hyphen or underscore characters")

func sharedAppValues(_ *helpers.Handler, id, name, description, logo, darkLogo stringattr.Type, disabled boolattr.Type, customAttributes jsonattr.Type) map[string]any {
	data := map[string]any{}
	stringattr.Get(id, data, "id")
	stringattr.Get(name, data, "name")
	stringattr.Get(description, data, "description")
	stringattr.Get(logo, data, "logo")
	stringattr.Get(darkLogo, data, "darkLogo")
	boolattr.GetNot(disabled, data, "enabled")
	if !customAttributes.IsNull() {
		jsonattr.Get(customAttributes, data, "customAttributes")
	}
	return data
}

func setSharedAppValues(_ *helpers.Handler, data map[string]any, id, name, description, logo, darkLogo *stringattr.Type, disabled *boolattr.Type, customAttributes *jsonattr.Type, createdTime *intattr.Type) {
	stringattr.Set(id, data, "id")
	stringattr.Set(name, data, "name")
	stringattr.Set(description, data, "description")
	stringattr.Set(logo, data, "logo")
	stringattr.SetDefault(darkLogo, data, "darkLogo", "")
	boolattr.SetNot(disabled, data, "enabled")
	values, ok := data["customAttributes"].(map[string]any)
	if !ok {
		values = map[string]any{}
	}
	jsonattr.Set(customAttributes, map[string]any{"customAttributes": values}, "customAttributes")
	intattr.Set(createdTime, data, "createdTime")
}

func setStringOrEmpty(s *stringattr.Type, data map[string]any, key string) {
	v, _ := data[key].(string)
	*s = stringattr.Value(v)
}

// Attribute Mapping

var AttributeMappingAttributes = map[string]schema.Attribute{
	"name":  stringattr.Required(),
	"value": stringattr.Required(),
	"type":  stringattr.Default(""),
}

type AttributeMappingModel struct {
	Name  stringattr.Type `tfsdk:"name"`
	Value stringattr.Type `tfsdk:"value"`
	Type  stringattr.Type `tfsdk:"type"`
}

func (m *AttributeMappingModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Value, data, "value")
	stringattr.Get(m.Type, data, "type")
	return data
}

func (m *AttributeMappingModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Name, data, "name")
	stringattr.Set(&m.Value, data, "value")
	setStringOrEmpty(&m.Type, data, "type")
}
