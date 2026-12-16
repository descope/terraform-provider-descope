package resource

import (
	"context"
	"slices"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

const MCPResourceType = "mcp"

const gatewayTag = "gateway"

var MCPResourceAttributes = map[string]schema.Attribute{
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

	"issuer_type":                      stringattr.Required(stringvalidator.OneOf("project", "mcpServer")),
	"override_project_settings":        boolattr.Default(false),
	"dynamic_registration":             objattr.Default[ResourceDynamicRegistrationModel](nil, ResourceDynamicRegistrationAttributes),
	"cimd":                             objattr.Default[ResourceCIMDModel](nil, ResourceCIMDAttributes),
	"use_template":                     boolattr.Default(false),
	"template_id":                      stringattr.Default(""),
	"login_page_url":                   stringattr.Default("", stringattr.URLValidator, stringvalidator.LengthAtMost(3000)),
	"skip_consent_screen":              boolattr.Default(false),
	"force_add_all_authorization_info": boolattr.Default(false),
	"tags":                             strsetattr.Default(),
	"fallback_client_logo":             stringattr.Default(""),
	"session_settings":                 objattr.Default[ResourceClientSessionSettingsModel](nil, ResourceClientSessionSettingsAttributes, ResourceClientSessionSettingsValidator),
}

var MCPResourceSchema = schema.Schema{
	MarkdownDescription: "Manages an MCP resource in a Descope project. An MCP resource is an MCP server that Descope issues access tokens for, identified by the URIs that clients request as the token audience, along with the settings for the clients that register against it.",
	Attributes:          MCPResourceAttributes,
}

type MCPResourceModel struct {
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

	IssuerType                   stringattr.Type                                  `tfsdk:"issuer_type"`
	OverrideProjectSettings      boolattr.Type                                    `tfsdk:"override_project_settings"`
	DynamicRegistration          objattr.Type[ResourceDynamicRegistrationModel]   `tfsdk:"dynamic_registration"`
	CIMD                         objattr.Type[ResourceCIMDModel]                  `tfsdk:"cimd"`
	UseTemplate                  boolattr.Type                                    `tfsdk:"use_template"`
	TemplateID                   stringattr.Type                                  `tfsdk:"template_id"`
	LoginPageURL                 stringattr.Type                                  `tfsdk:"login_page_url"`
	SkipConsentScreen            boolattr.Type                                    `tfsdk:"skip_consent_screen"`
	ForceAddAllAuthorizationInfo boolattr.Type                                    `tfsdk:"force_add_all_authorization_info"`
	Tags                         strsetattr.Type                                  `tfsdk:"tags"`
	FallbackClientLogo           stringattr.Type                                  `tfsdk:"fallback_client_logo"`
	SessionSettings              objattr.Type[ResourceClientSessionSettingsModel] `tfsdk:"session_settings"`
}

func (m *MCPResourceModel) Values(h *helpers.Handler) map[string]any {
	data := sharedResourceValues(h, m.Name, m.Description, m.URIs)
	data["type"] = MCPResourceType
	resourceScopesValues(h, data, m.PermissionsScopes, m.ConnectionsScopes)
	resourceTranslationValues(h, data, m.Translation)
	resourceRARValues(h, data, m.RARSchemas)

	settings := map[string]any{}
	stringattr.Get(m.IssuerType, settings, "issuerType")
	boolattr.Get(m.OverrideProjectSettings, settings, "overrideProjectSettings")
	enabledObjectValues(h, settings, "dynamicRegistration", m.DynamicRegistration, map[string]any{"enabled": false})
	enabledObjectValues(h, settings, "cimdSettings", m.CIMD, map[string]any{"enabled": false, "domainPolicies": map[string]any{"policies": []any{}}})
	boolattr.Get(m.UseTemplate, settings, "useTemplate")
	stringattr.Get(m.TemplateID, settings, "dynamicRegistrationTemplateId")
	stringattr.Get(m.LoginPageURL, settings, "loginPageURL")
	boolattr.Get(m.SkipConsentScreen, settings, "skipConsentScreen")
	boolattr.Get(m.ForceAddAllAuthorizationInfo, settings, "forceAddAllAuthorizationInfo")
	strsetattr.Get(m.Tags, settings, "tags", h)
	stringattr.Get(m.FallbackClientLogo, settings, "fallbackClientLogo")
	enabledObjectValues(h, settings, "sessionSettings", m.SessionSettings, map[string]any{"enabled": false})
	data["dynamicRegistrationSettings"] = settings
	return data
}

func (m *MCPResourceModel) SetValues(h *helpers.Handler, data map[string]any) {
	setSharedResourceValues(h, data, &m.Name, &m.Description, &m.URIs)
	setResourceScopesValues(h, data, &m.PermissionsScopes, &m.ConnectionsScopes)
	setResourceTranslationValues(h, data, &m.Translation)
	setResourceRARValues(h, data, &m.RARSchemas)

	settings, _ := data["dynamicRegistrationSettings"].(map[string]any)
	stringattr.SetDefault(&m.IssuerType, settings, "issuerType", "mcpServer")
	boolattr.SetDefault(&m.OverrideProjectSettings, settings, "overrideProjectSettings", false)
	setEnabledObjectValues(h, settings, "dynamicRegistration", &m.DynamicRegistration)
	setEnabledObjectValues(h, settings, "cimdSettings", &m.CIMD)
	boolattr.SetDefault(&m.UseTemplate, settings, "useTemplate", false)
	stringattr.SetDefault(&m.TemplateID, settings, "dynamicRegistrationTemplateId", "")
	stringattr.SetDefault(&m.LoginPageURL, settings, "loginPageURL", "")
	boolattr.SetDefault(&m.SkipConsentScreen, settings, "skipConsentScreen", false)
	boolattr.SetDefault(&m.ForceAddAllAuthorizationInfo, settings, "forceAddAllAuthorizationInfo", false)
	strsetattr.Set(&m.Tags, settings, "tags", h)
	stringattr.SetDefault(&m.FallbackClientLogo, settings, "fallbackClientLogo", "", stringattr.SkipIfAlreadySet)
	setEnabledObjectValues(h, settings, "sessionSettings", &m.SessionSettings)
}

func (m *MCPResourceModel) Validate(h *helpers.Handler) {
	validateResourceURIs(h, m.URIs)

	if !helpers.HasUnknownValues(m.Tags) && slices.Contains(slices.Collect(strsetattr.Iterator(m.Tags, h)), gatewayTag) {
		h.Invalid("The tags attribute cannot contain the %q tag, which is reserved for resources managed by an agent gateway", gatewayTag)
	}

	if !helpers.HasUnknownValues(m.UseTemplate, m.TemplateID) && m.UseTemplate.ValueBool() && m.TemplateID.ValueString() == "" {
		h.Missing("The template_id attribute must be set when use_template is true")
	}

	if helpers.HasUnknownValues(m.IssuerType, m.OverrideProjectSettings, m.DynamicRegistration, m.CIMD, m.UseTemplate, m.LoginPageURL) {
		return
	}
	projectIssuer := m.IssuerType.ValueString() == "project"
	if projectIssuer && m.DynamicRegistration.IsSet() {
		h.Conflict("The dynamic_registration attribute cannot be set when issuer_type is project, as clients then register through the project's own dynamic registration settings")
	}
	if projectIssuer && m.CIMD.IsSet() && !m.OverrideProjectSettings.ValueBool() {
		h.Conflict("The cimd attribute cannot be set when issuer_type is project unless override_project_settings is true, as the project's own settings are used otherwise")
	}
	if (m.DynamicRegistration.IsSet() || m.CIMD.IsSet()) && !projectIssuer && !m.UseTemplate.ValueBool() && m.LoginPageURL.ValueString() == "" {
		h.Missing("The login_page_url attribute must be set when dynamic_registration or cimd is set, unless use_template is true or issuer_type is project")
	}
}

func (m *MCPResourceModel) DeletionProtectionDefault(_ context.Context) bool {
	return true
}

func (m *MCPResourceModel) GetID() stringattr.Type {
	return m.ID
}

func (m *MCPResourceModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *MCPResourceModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}
