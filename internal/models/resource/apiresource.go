package resource

import (
	"context"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

const APIResourceType = "api"

var APIResourceAttributes = map[string]schema.Attribute{
	"id":                  stringattr.Identifier(),
	"project_id":          stringattr.Required(stringplanmodifier.RequiresReplace()),
	"deletion_protection": boolattr.Nullable(),
	"name":                stringattr.Required(stringattr.StandardLenValidator),
	"description":         stringattr.Default("", stringvalidator.LengthAtMost(1000)),
	"uris":                strlistattr.Required(listvalidator.SizeAtLeast(1), listvalidator.UniqueValues(), listvalidator.ValueStringsAre(stringattr.NonEmptyValidator, stringvalidator.LengthAtMost(3000))),
	"permissions_scopes":  listattr.Default[ResourceScopeModel](ResourceScopeAttributes),
	"connections_scopes":  listattr.Default[ResourceScopeModel](ResourceScopeAttributes),
	"translation":         objattr.Default[ResourceTranslationModel](nil, ResourceTranslationAttributes),
	"rar_schemas":         listattr.Default[ResourceRARSchemaModel](ResourceRARSchemaAttributes, listvalidator.SizeAtMost(50)),

	"id_jag_target":    objattr.Default[ResourceIDJagTargetModel](nil, ResourceIDJagTargetAttributes),
	"session_settings": objattr.Default[ResourceKeySessionSettingsModel](nil, ResourceKeySessionSettingsAttributes),
}

var APIResourceSchema = schema.Schema{
	MarkdownDescription: "Manages an API resource in a Descope project. An API resource is an API that Descope issues access tokens for, identified by the URIs that clients request as the token audience.",
	Attributes:          APIResourceAttributes,
}

type APIResourceModel struct {
	ID                 stringattr.Type                        `tfsdk:"id"`
	ProjectID          stringattr.Type                        `tfsdk:"project_id"`
	DeletionProtection boolattr.Type                          `tfsdk:"deletion_protection"`
	Name               stringattr.Type                        `tfsdk:"name"`
	Description        stringattr.Type                        `tfsdk:"description"`
	URIs               strlistattr.Type                       `tfsdk:"uris"`
	PermissionsScopes  listattr.Type[ResourceScopeModel]      `tfsdk:"permissions_scopes"`
	ConnectionsScopes  listattr.Type[ResourceScopeModel]      `tfsdk:"connections_scopes"`
	Translation        objattr.Type[ResourceTranslationModel] `tfsdk:"translation"`
	RARSchemas         listattr.Type[ResourceRARSchemaModel]  `tfsdk:"rar_schemas"`

	IDJagTarget     objattr.Type[ResourceIDJagTargetModel]        `tfsdk:"id_jag_target"`
	SessionSettings objattr.Type[ResourceKeySessionSettingsModel] `tfsdk:"session_settings"`
}

func (m *APIResourceModel) Values(h *helpers.Handler) map[string]any {
	data := sharedResourceValues(h, m.Name, m.Description, m.URIs)
	data["type"] = APIResourceType
	resourceScopesValues(h, data, m.PermissionsScopes, m.ConnectionsScopes)
	resourceTranslationValues(h, data, m.Translation)
	resourceRARValues(h, data, m.RARSchemas)
	objattr.Get(m.IDJagTarget, data, "idJagTarget", h)
	enabledObjectValues(h, data, "sessionSettings", m.SessionSettings, map[string]any{"enabled": false})
	return data
}

func (m *APIResourceModel) SetValues(h *helpers.Handler, data map[string]any) {
	setSharedResourceValues(h, data, &m.Name, &m.Description, &m.URIs)
	setResourceScopesValues(h, data, &m.PermissionsScopes, &m.ConnectionsScopes)
	setResourceTranslationValues(h, data, &m.Translation)
	setResourceRARValues(h, data, &m.RARSchemas)
	objattr.Set(&m.IDJagTarget, data, "idJagTarget", h, objattr.AlwaysSetAttributeValue)
	setEnabledObjectValues(h, data, "sessionSettings", &m.SessionSettings)
}

func (m *APIResourceModel) Validate(h *helpers.Handler) {
	validateResourceURIs(h, m.URIs)
}

func (m *APIResourceModel) DeletionProtectionDefault(_ context.Context) bool {
	return true
}

func (m *APIResourceModel) GetID() stringattr.Type {
	return m.ID
}

func (m *APIResourceModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *APIResourceModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}
