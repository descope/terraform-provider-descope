package resource

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var ResourceDynamicRegistrationAttributes = map[string]schema.Attribute{
	"flow_id":                            stringattr.Default(""),
	"disable_approved_scopes_as_default": boolattr.Default(false),
}

type ResourceDynamicRegistrationModel struct {
	FlowID                         stringattr.Type `tfsdk:"flow_id"`
	DisableApprovedScopesAsDefault boolattr.Type   `tfsdk:"disable_approved_scopes_as_default"`
}

func (m *ResourceDynamicRegistrationModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	data["enabled"] = true
	stringattr.Get(m.FlowID, data, "flowId")
	boolattr.Get(m.DisableApprovedScopesAsDefault, data, "disableApprovedScopesAsDefault")
	return data
}

func (m *ResourceDynamicRegistrationModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.SetDefault(&m.FlowID, data, "flowId", "")
	boolattr.SetDefault(&m.DisableApprovedScopesAsDefault, data, "disableApprovedScopesAsDefault", false)
}
