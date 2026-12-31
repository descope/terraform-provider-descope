package attribute

import (
	"context"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

const userTenantLevelReplacementDescription = "Changing whether the attribute is tenant level replaces it, except from an unset value to false."

var userTenantLevelReplacement = boolplanmodifier.RequiresReplaceIf(isUserTenantLevelReplacement, userTenantLevelReplacementDescription, userTenantLevelReplacementDescription)

var UserAttributeSchema = schema.Schema{
	MarkdownDescription: "Manages a single user custom attribute definition in a Descope project.",
	Attributes:          UserAttributeAttributes,
}

var UserAttributeAttributes = map[string]schema.Attribute{
	"id":                   stringattr.Required(stringattr.MachineIDValidator, stringvalidator.LengthAtMost(20), stringplanmodifier.RequiresReplace()),
	"project_id":           stringattr.Required(stringplanmodifier.RequiresReplace()),
	"name":                 stringattr.Required(stringattr.StandardLenValidator),
	"type":                 stringattr.Required(typeValidator, stringplanmodifier.RequiresReplace()),
	"select_options":       strsetattr.Default(setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1))),
	"tenant_level":         boolattr.Default(false, userTenantLevelReplacement),
	"widget_authorization": objattr.Default(widgetAuthorizationDefault, WidgetAuthorizationAttributes),
}

type UserAttributeModel struct {
	AttributeModel
	TenantLevel         boolattr.Type                          `tfsdk:"tenant_level"`
	WidgetAuthorization objattr.Type[widgetAuthorizationModel] `tfsdk:"widget_authorization"`
}

func (m *UserAttributeModel) Values(h *helpers.Handler) map[string]any {
	data := m.AttributeModel.Values(h)
	boolattr.Get(m.TenantLevel, data, "tenantLevel")
	objattr.Get(m.WidgetAuthorization, data, helpers.RootKey, h)
	return data
}

func (m *UserAttributeModel) SetValues(h *helpers.Handler, data map[string]any) {
	m.AttributeModel.SetValues(h, data)
	boolattr.Set(&m.TenantLevel, data, "tenantLevel")
	objattr.Set(&m.WidgetAuthorization, data, helpers.RootKey, h)
}

func isUserTenantLevelReplacement(_ context.Context, req planmodifier.BoolRequest, resp *boolplanmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = req.PlanValue.IsUnknown() || req.PlanValue.ValueBool() != req.StateValue.ValueBool()
}
