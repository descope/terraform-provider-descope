package resource

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/jsonattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var ResourceRARSchemaAttributes = map[string]schema.Attribute{
	"type":   stringattr.Required(stringattr.NonEmptyValidator, stringvalidator.LengthAtMost(200)),
	"schema": jsonattr.Default("{}"),
}

type ResourceRARSchemaModel struct {
	Type   stringattr.Type `tfsdk:"type"`
	Schema jsonattr.Type   `tfsdk:"schema"`
}

func (m *ResourceRARSchemaModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Type, data, "type")
	jsonattr.Get(m.Schema, data, "schema")
	return data
}

func (m *ResourceRARSchemaModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Type, data, "type")
	jsonattr.Set(&m.Schema, data, "schema")
}
