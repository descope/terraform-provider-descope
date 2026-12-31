package apps

import (
	"context"
	"reflect"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/jsonattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var WSFedAppSchema = schema.Schema{
	MarkdownDescription: "Manages a single WS-Federation federated application where Descope acts as the identity provider.",
	Attributes:          WSFedAppAttributes,
}

var WSFedAppAttributes = map[string]schema.Attribute{
	"id":                  stringattr.Optional(stringplanmodifier.RequiresReplace(), appIDValidator),
	"project_id":          stringattr.Required(stringplanmodifier.RequiresReplace()),
	"deletion_protection": boolattr.Nullable(),
	"name":                stringattr.Required(stringattr.StandardLenValidator),
	"description":         stringattr.Default("", stringvalidator.LengthAtMost(100000)),
	"logo":                stringattr.Default(""),
	"dark_logo":           stringattr.Default(""),
	"disabled":            boolattr.Default(false),
	"assigned_role_ids":   strsetattr.Default(),
	"custom_attributes":   stringattr.Default("{}", stringattr.NonEmptyValidator, stringattr.JSONValidator(), jsonattr.UseStateWhenEquivalent()),
	"created_time":        intattr.Generated(),

	"realm":                       stringattr.Default(""),
	"reply_url":                   stringattr.Default(""),
	"reply_allowed_callback_urls": strsetattr.Default(),
	"login_page_url":              stringattr.Optional(),
	"attribute_mapping":           listattr.Default[AttributeMappingModel](AttributeMappingAttributes),
	"groups_mapping":              listattr.Default[GroupsMappingModel](GroupsMappingAttributes),
	"force_authentication":        boolattr.Default(false),
	"logout_redirect_url":         stringattr.Default(""),
	"error_redirect_url":          stringattr.Default(""),
	"idp_certificate":             stringattr.Generated(),
	"idp_metadata_url":            stringattr.Generated(),
	"idp_entity_id":               stringattr.Generated(),
	"idp_sso_url":                 stringattr.Generated(),
	"idp_initiated_url":           stringattr.Generated(),
	"idp_logout_url":              stringattr.Generated(),
}

// Model

type WSFedAppModel struct {
	ID                 stringattr.Type `tfsdk:"id"`
	ProjectID          stringattr.Type `tfsdk:"project_id"`
	DeletionProtection boolattr.Type   `tfsdk:"deletion_protection"`
	Name               stringattr.Type `tfsdk:"name"`
	Description        stringattr.Type `tfsdk:"description"`
	Logo               stringattr.Type `tfsdk:"logo"`
	DarkLogo           stringattr.Type `tfsdk:"dark_logo"`
	Disabled           boolattr.Type   `tfsdk:"disabled"`
	AssignedRoleIDs    strsetattr.Type `tfsdk:"assigned_role_ids"`
	CustomAttributes   jsonattr.Type   `tfsdk:"custom_attributes"`
	CreatedTime        intattr.Type    `tfsdk:"created_time"`

	Realm                    stringattr.Type                      `tfsdk:"realm"`
	ReplyURL                 stringattr.Type                      `tfsdk:"reply_url"`
	ReplyAllowedCallbackURLs strsetattr.Type                      `tfsdk:"reply_allowed_callback_urls"`
	LoginPageURL             stringattr.Type                      `tfsdk:"login_page_url"`
	AttributeMapping         listattr.Type[AttributeMappingModel] `tfsdk:"attribute_mapping"`
	GroupsMapping            listattr.Type[GroupsMappingModel]    `tfsdk:"groups_mapping"`
	ForceAuthentication      boolattr.Type                        `tfsdk:"force_authentication"`
	LogoutRedirectURL        stringattr.Type                      `tfsdk:"logout_redirect_url"`
	ErrorRedirectURL         stringattr.Type                      `tfsdk:"error_redirect_url"`
	IDPCertificate           stringattr.Type                      `tfsdk:"idp_certificate"`
	IDPMetadataURL           stringattr.Type                      `tfsdk:"idp_metadata_url"`
	IDPEntityID              stringattr.Type                      `tfsdk:"idp_entity_id"`
	IDPSSOURL                stringattr.Type                      `tfsdk:"idp_sso_url"`
	IDPInitiatedURL          stringattr.Type                      `tfsdk:"idp_initiated_url"`
	IDPLogoutURL             stringattr.Type                      `tfsdk:"idp_logout_url"`
}

func (m *WSFedAppModel) Values(h *helpers.Handler) map[string]any {
	data := sharedAppValues(h, m.ID, m.Name, m.Description, m.Logo, m.DarkLogo, m.Disabled, m.CustomAttributes)
	strsetattr.Get(m.AssignedRoleIDs, data, "assignedRoleIds", h)
	stringattr.Get(m.Realm, data, "realm")
	stringattr.Get(m.ReplyURL, data, "replyUrl")
	strsetattr.Get(m.ReplyAllowedCallbackURLs, data, "replyAllowedCallbacks", h)
	stringattr.Get(m.LoginPageURL, data, "loginPageUrl")
	listattr.Get(m.AttributeMapping, data, "attributeMapping", h)
	listattr.Get(m.GroupsMapping, data, "groupsMapping", h)
	boolattr.Get(m.ForceAuthentication, data, "forceAuthentication")
	stringattr.Get(m.LogoutRedirectURL, data, "logoutRedirectUrl")
	stringattr.Get(m.ErrorRedirectURL, data, "errorRedirectUrl")
	return data
}

func (m *WSFedAppModel) SetValues(h *helpers.Handler, data map[string]any) {
	setSharedAppValues(h, data, &m.ID, &m.Name, &m.Description, &m.Logo, &m.DarkLogo, &m.Disabled, &m.CustomAttributes, &m.CreatedTime)
	strsetattr.Set(&m.AssignedRoleIDs, data, "assignedRoleIds", h)
	if settings, ok := data["wsfedSettings"].(map[string]any); ok {
		stringattr.Set(&m.Realm, settings, "realm")
		stringattr.Set(&m.ReplyURL, settings, "replyUrl")
		strsetattr.Set(&m.ReplyAllowedCallbackURLs, settings, "replyAllowedCallbacks", h)
		stringattr.Set(&m.LoginPageURL, settings, "loginPageUrl")
		listattr.Set(&m.AttributeMapping, settings, "attributeMapping", h)
		listattr.Set(&m.GroupsMapping, settings, "groupsMapping", h)
		boolattr.Set(&m.ForceAuthentication, settings, "forceAuthentication")
		stringattr.Set(&m.LogoutRedirectURL, settings, "logoutRedirectUrl")
		stringattr.Set(&m.ErrorRedirectURL, settings, "errorRedirectUrl")
		stringattr.Set(&m.IDPCertificate, settings, "idpCert")
		stringattr.Set(&m.IDPMetadataURL, settings, "idpMetadataUrl")
		stringattr.Set(&m.IDPEntityID, settings, "idpEntityId")
		stringattr.Set(&m.IDPSSOURL, settings, "idpSsoUrl")
		stringattr.Set(&m.IDPInitiatedURL, settings, "idpInitiatedUrl")
		stringattr.Set(&m.IDPLogoutURL, settings, "idpLogoutUrl")
	}
}

func (m *WSFedAppModel) ModifyPlan(_ *helpers.Handler, _, state *WSFedAppModel) {
	if !reflect.DeepEqual(m, state) {
		m.IDPMetadataURL, m.IDPEntityID, m.IDPSSOURL = types.StringUnknown(), types.StringUnknown(), types.StringUnknown()
		m.IDPInitiatedURL, m.IDPLogoutURL = types.StringUnknown(), types.StringUnknown()
	}
}

func (m *WSFedAppModel) DeletionProtectionDefault(_ context.Context) bool {
	return true
}

func (m *WSFedAppModel) GetID() stringattr.Type {
	return m.ID
}

func (m *WSFedAppModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *WSFedAppModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}

// Groups Mapping

var GroupsMappingAttributes = map[string]schema.Attribute{
	"name":        stringattr.Required(),
	"type":        stringattr.Required(),
	"filter_type": stringattr.Required(),
	"value":       stringattr.Required(),
	"roles":       listattr.Default[RoleGroupMappingModel](RoleGroupMappingAttributes),
}

type GroupsMappingModel struct {
	Name       stringattr.Type                      `tfsdk:"name"`
	Type       stringattr.Type                      `tfsdk:"type"`
	FilterType stringattr.Type                      `tfsdk:"filter_type"`
	Value      stringattr.Type                      `tfsdk:"value"`
	Roles      listattr.Type[RoleGroupMappingModel] `tfsdk:"roles"`
}

func (m *GroupsMappingModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Type, data, "type")
	stringattr.Get(m.FilterType, data, "filterType")
	stringattr.Get(m.Value, data, "value")
	listattr.Get(m.Roles, data, "roles", h)
	return data
}

func (m *GroupsMappingModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Name, data, "name")
	stringattr.Set(&m.Type, data, "type")
	stringattr.Set(&m.FilterType, data, "filterType")
	stringattr.Set(&m.Value, data, "value")
	listattr.Set(&m.Roles, data, "roles", h)
}

// Role Group Mapping

var RoleGroupMappingAttributes = map[string]schema.Attribute{
	"id":   stringattr.Required(),
	"name": stringattr.Required(),
}

type RoleGroupMappingModel struct {
	ID   stringattr.Type `tfsdk:"id"`
	Name stringattr.Type `tfsdk:"name"`
}

func (m *RoleGroupMappingModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.ID, data, "id")
	stringattr.Get(m.Name, data, "name")
	return data
}

func (m *RoleGroupMappingModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.ID, data, "id")
	stringattr.Set(&m.Name, data, "name")
}
