package accesskey

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/jsonattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var AccessKeyAttributes = map[string]schema.Attribute{
	"id":                stringattr.Identifier(),
	"project_id":        stringattr.Required(stringplanmodifier.RequiresReplace()),
	"name":              stringattr.Required(),
	"description":       stringattr.Default("", stringattr.StandardLenValidator),
	"status":            stringattr.Default("active", stringvalidator.OneOf("active", "inactive")),
	"expire_time":       intattr.Default(0, int64planmodifier.RequiresReplace()),
	"bound_user_id":     stringattr.Optional(stringplanmodifier.RequiresReplace()),
	"roles":             strlistattr.Default(stringattr.NonEmptyValidator),
	"tenants":           listattr.Default[AccessKeyTenantModel](AccessKeyTenantAttributes),
	"custom_claims":     jsonattr.Default("{}"),
	"custom_attributes": jsonattr.Default("{}"),
	"permitted_ips":     strlistattr.Default(),
	"resource":          objattr.Default[AccessKeyResourceModel](nil, AccessKeyResourceAttributes),
	"client_id":         stringattr.Identifier(),
	"created_time":      intattr.Generated(),
	"created_by":        stringattr.Generated(),
	"cleartext":         stringattr.SecretGenerated(false),
}

var Schema = schema.Schema{
	Attributes: AccessKeyAttributes,
}

type AccessKeyModel struct {
	ID               stringattr.Type                      `tfsdk:"id"`
	ProjectID        stringattr.Type                      `tfsdk:"project_id"`
	Name             stringattr.Type                      `tfsdk:"name"`
	Description      stringattr.Type                      `tfsdk:"description"`
	Status           stringattr.Type                      `tfsdk:"status"`
	ExpireTime       intattr.Type                         `tfsdk:"expire_time"`
	BoundUserID      stringattr.Type                      `tfsdk:"bound_user_id"`
	Roles            strlistattr.Type                     `tfsdk:"roles"`
	Tenants          listattr.Type[AccessKeyTenantModel]  `tfsdk:"tenants"`
	CustomClaims     jsonattr.Type                        `tfsdk:"custom_claims"`
	CustomAttributes jsonattr.Type                        `tfsdk:"custom_attributes"`
	PermittedIPs     strlistattr.Type                     `tfsdk:"permitted_ips"`
	Resource         objattr.Type[AccessKeyResourceModel] `tfsdk:"resource"`
	ClientID         stringattr.Type                      `tfsdk:"client_id"`
	CreatedTime      intattr.Type                         `tfsdk:"created_time"`
	CreatedBy        stringattr.Type                      `tfsdk:"created_by"`
	Cleartext        stringattr.Type                      `tfsdk:"cleartext"`
}

func (m *AccessKeyModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Description, data, "description")
	stringattr.Get(m.Status, data, "status")
	intattr.Get(m.ExpireTime, data, "expireTime")
	stringattr.Get(m.BoundUserID, data, "boundUserId")
	strlistattr.Get(m.Roles, data, "roleNames", h)
	listattr.Get(m.Tenants, data, "keyTenants", h)
	jsonattr.Get(m.CustomClaims, data, "customClaims")
	jsonattr.Get(m.CustomAttributes, data, "customAttributes")
	strlistattr.Get(m.PermittedIPs, data, "permittedIps", h)
	objattr.Get(m.Resource, data, "resource", h)
	if m.ID.ValueString() != "" && m.Resource.IsNull() {
		delete(data, "resource")
		data["removeResource"] = true // turns a resource-bound key back into a regular key, and does nothing to a regular key
	}

	if m.ID.ValueString() == "" && m.Status.ValueString() == "inactive" {
		h.Invalid("Cannot set status to inactive when creating a new access key")
	}

	if !helpers.HasUnknownValues(m.Roles, m.Tenants) {
		if !m.Roles.IsEmpty() && !m.Tenants.IsEmpty() {
			h.Conflict("The roles attribute cannot be set when tenants is set; specify the roles within each tenant object instead")
		}
	}
	if !helpers.HasUnknownValues(m.Resource, m.Roles, m.Tenants) && !m.Resource.IsNull() {
		if !m.Roles.IsEmpty() {
			h.Conflict("The roles attribute cannot be set when resource is set; the access key gets its permissions from the resource scopes")
		}
		for tenant := range listattr.Iterator(m.Tenants, h) {
			if !tenant.Roles.IsUnknown() && !tenant.Roles.IsEmpty() {
				h.Conflict("The roles of a tenant cannot be set when resource is set; the access key gets its permissions from the resource scopes")
				break
			}
		}
	}

	return data
}

// ModifyPlan fails a plan that removes the resource of a key bound to a user, which the server always rejects: the
// key would otherwise get all of the user's roles. A plan that replaces the key creates a new one and gets a
// zero-value state here, so it passes.
func (m *AccessKeyModel) ModifyPlan(h *helpers.Handler, _, state *AccessKeyModel) {
	if state.ID.IsNull() || state.Resource.IsNull() || state.BoundUserID.ValueString() == "" {
		return
	}
	if m.Resource.IsNull() {
		h.Invalid("The access key %s has a bound_user_id and is bound to a resource, but the configuration has no resource block. If the resource was set outside Terraform, for example in the console or before an import, add a matching resource block to the configuration. The resource of an access key with a bound_user_id cannot be removed, since the key would then get all of the user's roles: to remove it, destroy the access key and create it again without one", state.ID.ValueString())
	}
}

func (m *AccessKeyModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Name, data, "name")
	stringattr.Set(&m.Description, data, "description")
	stringattr.Set(&m.Status, data, "status")
	intattr.Set(&m.ExpireTime, data, "expireTime")
	stringattr.Set(&m.BoundUserID, data, "boundUserId")
	strlistattr.Set(&m.Roles, data, "roleNames", h)
	listattr.Set(&m.Tenants, data, "keyTenants", h)
	jsonattr.Set(&m.CustomClaims, data, "customClaims", jsonattr.SkipIfAlreadySet)
	jsonattr.Set(&m.CustomAttributes, data, "customAttributes", jsonattr.SkipIfAlreadySet)
	strlistattr.Set(&m.PermittedIPs, data, "permittedIps", h)
	// always read the resource back so a binding made outside Terraform shows up as drift, and read an unbound
	// key's missing or empty resource as null so it plans no changes
	if resource, _ := data["resource"].(map[string]any); resource["id"] == nil || resource["id"] == "" {
		m.Resource = objattr.Value[AccessKeyResourceModel](nil)
	} else {
		objattr.Set(&m.Resource, data, "resource", h, objattr.AlwaysSetAttributeValue)
	}
	stringattr.Set(&m.ClientID, data, "clientId")
	intattr.Set(&m.CreatedTime, data, "createdTime")
	stringattr.Set(&m.CreatedBy, data, "createdBy")
	stringattr.Set(&m.Cleartext, data, "cleartext")
}

func (m *AccessKeyModel) GetID() stringattr.Type {
	return m.ID
}

func (m *AccessKeyModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *AccessKeyModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}
