package apps

import (
	"maps"
	"slices"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/setattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/settings"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var OIDCAppWellKnownCustomizationAttributes = map[string]schema.Attribute{
	"enabled":          boolattr.Default(false),
	"hidden_fields":    strsetattr.Default(),
	"removed_values":   setattr.Default[settings.WellKnownRemovedValuesModel](settings.WellKnownRemovedValuesAttributes),
	"scopes_supported": objattr.Default(settings.WellKnownValueDeltaDefault, settings.WellKnownValueDeltaAttributes),
	"claims_supported": objattr.Default(settings.WellKnownValueDeltaDefault, settings.WellKnownValueDeltaAttributes),
}

var OIDCAppWellKnownCustomizationDefault = &OIDCAppWellKnownCustomizationModel{
	Enabled:         boolattr.Value(false),
	HiddenFields:    strsetattr.Empty(),
	RemovedValues:   setattr.Empty[settings.WellKnownRemovedValuesModel](),
	ScopesSupported: objattr.Value(settings.WellKnownValueDeltaDefault),
	ClaimsSupported: objattr.Value(settings.WellKnownValueDeltaDefault),
}

type OIDCAppWellKnownCustomizationModel struct {
	Enabled         boolattr.Type                                      `tfsdk:"enabled"`
	HiddenFields    strsetattr.Type                                    `tfsdk:"hidden_fields"`
	RemovedValues   setattr.Type[settings.WellKnownRemovedValuesModel] `tfsdk:"removed_values"`
	ScopesSupported objattr.Type[settings.WellKnownValueDeltaModel]    `tfsdk:"scopes_supported"`
	ClaimsSupported objattr.Type[settings.WellKnownValueDeltaModel]    `tfsdk:"claims_supported"`
}

func (m *OIDCAppWellKnownCustomizationModel) Values(h *helpers.Handler) map[string]any {
	m.Validate(h)
	data := map[string]any{}
	boolattr.Get(m.Enabled, data, "enabled")
	strsetattr.Get(m.HiddenFields, data, "hiddenFields", h)
	removed := map[string]any{}
	for r := range setattr.Iterator(m.RemovedValues, h) {
		list := map[string]any{}
		strsetattr.Get(r.FieldValues, list, "values", h)
		removed[r.Field.ValueString()] = list
	}
	data["removedValues"] = removed
	objattr.Get(m.ScopesSupported, data, "scopesSupported", h)
	objattr.Get(m.ClaimsSupported, data, "claimsSupported", h)
	return data
}

func (m *OIDCAppWellKnownCustomizationModel) SetValues(h *helpers.Handler, data map[string]any) {
	m.Enabled = boolattr.Value(false)
	boolattr.Set(&m.Enabled, data, "enabled")
	strsetattr.Set(&m.HiddenFields, data, "hiddenFields", h)
	stored, _ := data["removedValues"].(map[string]any)
	removed := []any{}
	for _, field := range slices.Sorted(maps.Keys(stored)) {
		list, _ := stored[field].(map[string]any)
		removed = append(removed, map[string]any{"field": field, "values": list["values"]})
	}
	setattr.Set(&m.RemovedValues, map[string]any{"removedValues": removed}, "removedValues", h)
	setOIDCAppObject(h, data, "scopesSupported", &m.ScopesSupported)
	setOIDCAppObject(h, data, "claimsSupported", &m.ClaimsSupported)
}

func (m *OIDCAppWellKnownCustomizationModel) Validate(h *helpers.Handler) {
	seen := map[string]bool{}
	for r := range setattr.Iterator(m.RemovedValues, h) {
		if helpers.HasUnknownValues(r.Field) {
			continue
		}
		field := r.Field.ValueString()
		if seen[field] {
			h.Invalid("The removed_values attribute in well_known_customization has more than one entry for the field %q", field)
		}
		seen[field] = true
	}
}

func setOIDCAppObject[T any, M helpers.Model[T]](h *helpers.Handler, data map[string]any, key string, o *objattr.Type[T]) {
	values, ok := data[key].(map[string]any)
	if !ok {
		values = map[string]any{}
	}
	objattr.Set[T, M](o, map[string]any{key: values}, key, h, objattr.AlwaysSetAttributeValue)
}
