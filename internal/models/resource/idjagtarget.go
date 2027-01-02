package resource

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var ResourceIDJagTargetAttributes = map[string]schema.Attribute{
	"authorization_server": stringattr.Required(stringattr.NonEmptyValidator, stringattr.URLValidator, stringvalidator.LengthAtMost(3000)),
	"target_tenant":        stringattr.Default("", stringvalidator.LengthAtMost(255)),
}

type ResourceIDJagTargetModel struct {
	AuthorizationServer stringattr.Type `tfsdk:"authorization_server"`
	TargetTenant        stringattr.Type `tfsdk:"target_tenant"`
}

func (m *ResourceIDJagTargetModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.AuthorizationServer, data, "authorizationServer")
	stringattr.Get(m.TargetTenant, data, "targetTenant")
	return data
}

func (m *ResourceIDJagTargetModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.AuthorizationServer, data, "authorizationServer")
	stringattr.SetDefault(&m.TargetTenant, data, "targetTenant", "")
}
