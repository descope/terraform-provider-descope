package resource

import (
	"regexp"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var resourceScopeNameValidator = stringvalidator.RegexMatches(regexp.MustCompile(`^[!#-\[\]-~]+$`), "must only contain printable ASCII characters, without spaces, double quotes or backslashes")

var ResourceScopeAttributes = map[string]schema.Attribute{
	"name":        stringattr.Required(stringvalidator.LengthAtMost(1000), resourceScopeNameValidator),
	"description": stringattr.Default("", stringvalidator.LengthAtMost(100000)),
	"optional":    boolattr.Default(false),
	"values":      strlistattr.Default(),
}

type ResourceScopeModel struct {
	Name        stringattr.Type  `tfsdk:"name"`
	Description stringattr.Type  `tfsdk:"description"`
	Optional    boolattr.Type    `tfsdk:"optional"`
	ScopeValues strlistattr.Type `tfsdk:"values"`
}

func (m *ResourceScopeModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Description, data, "description")
	boolattr.Get(m.Optional, data, "optional")
	strlistattr.Get(m.ScopeValues, data, "values", h)
	return data
}

func (m *ResourceScopeModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Name, data, "name")
	stringattr.SetDefault(&m.Description, data, "description", "")
	boolattr.SetDefault(&m.Optional, data, "optional", false)
	strlistattr.Set(&m.ScopeValues, data, "values", h)
}
