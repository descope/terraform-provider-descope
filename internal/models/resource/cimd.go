package resource

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var ResourceCIMDAttributes = map[string]schema.Attribute{
	"domain_policies": listattr.Required[ResourceCIMDDomainPolicyModel](ResourceCIMDDomainPolicyAttributes, listvalidator.SizeAtLeast(1), listvalidator.SizeAtMost(100)),
}

type ResourceCIMDModel struct {
	DomainPolicies listattr.Type[ResourceCIMDDomainPolicyModel] `tfsdk:"domain_policies"`
}

func (m *ResourceCIMDModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	data["enabled"] = true
	policies := map[string]any{}
	listattr.Get(m.DomainPolicies, policies, "policies", h)
	data["domainPolicies"] = policies
	return data
}

func (m *ResourceCIMDModel) SetValues(h *helpers.Handler, data map[string]any) {
	policies, _ := data["domainPolicies"].(map[string]any)
	listattr.Set(&m.DomainPolicies, policies, "policies", h)
}

var ResourceCIMDDomainPolicyAttributes = map[string]schema.Attribute{
	"domain_pattern": stringattr.Required(stringattr.NonEmptyValidator, stringvalidator.LengthAtMost(500)),
	"enabled":        boolattr.Required(),
}

type ResourceCIMDDomainPolicyModel struct {
	DomainPattern stringattr.Type `tfsdk:"domain_pattern"`
	Enabled       boolattr.Type   `tfsdk:"enabled"`
}

func (m *ResourceCIMDDomainPolicyModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.DomainPattern, data, "domainPattern")
	boolattr.Get(m.Enabled, data, "enabled")
	return data
}

func (m *ResourceCIMDDomainPolicyModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.DomainPattern, data, "domainPattern")
	boolattr.SetDefault(&m.Enabled, data, "enabled", false)
}
