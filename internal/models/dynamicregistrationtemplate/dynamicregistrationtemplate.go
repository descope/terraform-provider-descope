package dynamicregistrationtemplate

import (
	"strconv"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var Schema = schema.Schema{
	MarkdownDescription: "Manages a single dynamic registration template in a Descope project. A dynamic registration template holds the client defaults, such as the login page, session settings and tags, that MCP clients registering dynamically with an MCP server resource receive.",
	Attributes:          DynamicRegistrationTemplateAttributes,
}

var DynamicRegistrationTemplateAttributes = map[string]schema.Attribute{
	"id":                               stringattr.Identifier(),
	"project_id":                       stringattr.Required(stringplanmodifier.RequiresReplace()),
	"name":                             stringattr.Required(stringvalidator.LengthAtLeast(1)),
	"description":                      stringattr.Default(""),
	"login_page_url":                   stringattr.Default(""),
	"session_settings":                 objattr.Optional[SessionSettingsModel](SessionSettingsAttributes),
	"skip_consent_screen":              boolattr.Default(false),
	"force_add_all_authorization_info": boolattr.Default(false),
	"tags":                             strsetattr.Default(),
	"fallback_client_logo":             stringattr.Default(""),
	"created_time":                     intattr.Generated(),
}

type DynamicRegistrationTemplateModel struct {
	ID                           stringattr.Type                    `tfsdk:"id"`
	ProjectID                    stringattr.Type                    `tfsdk:"project_id"`
	Name                         stringattr.Type                    `tfsdk:"name"`
	Description                  stringattr.Type                    `tfsdk:"description"`
	LoginPageURL                 stringattr.Type                    `tfsdk:"login_page_url"`
	SessionSettings              objattr.Type[SessionSettingsModel] `tfsdk:"session_settings"`
	SkipConsentScreen            boolattr.Type                      `tfsdk:"skip_consent_screen"`
	ForceAddAllAuthorizationInfo boolattr.Type                      `tfsdk:"force_add_all_authorization_info"`
	Tags                         strsetattr.Type                    `tfsdk:"tags"`
	FallbackClientLogo           stringattr.Type                    `tfsdk:"fallback_client_logo"`
	CreatedTime                  intattr.Type                       `tfsdk:"created_time"`
}

func (m *DynamicRegistrationTemplateModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Description, data, "description")
	stringattr.Get(m.LoginPageURL, data, "loginPageURL")
	objattr.Get(m.SessionSettings, data, "sessionSettings", h)
	boolattr.Get(m.SkipConsentScreen, data, "skipConsentScreen")
	boolattr.Get(m.ForceAddAllAuthorizationInfo, data, "forceAddAllAuthorizationInfo")
	strsetattr.Get(m.Tags, data, "tags", h)
	stringattr.Get(m.FallbackClientLogo, data, "fallbackClientLogo")
	return data
}

func (m *DynamicRegistrationTemplateModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.ID, data, "id")
	stringattr.Set(&m.Name, data, "name")
	stringattr.SetDefault(&m.Description, data, "description", "")
	stringattr.SetDefault(&m.LoginPageURL, data, "loginPageURL", "")
	objattr.Set(&m.SessionSettings, data, "sessionSettings", h)
	boolattr.SetDefault(&m.SkipConsentScreen, data, "skipConsentScreen", false)
	boolattr.SetDefault(&m.ForceAddAllAuthorizationInfo, data, "forceAddAllAuthorizationInfo", false)
	strsetattr.Set(&m.Tags, data, "tags", h)
	stringattr.SetDefault(&m.FallbackClientLogo, data, "fallbackClientLogo", "")
	setInt64(&m.CreatedTime, data, "createdTime")
}

func (m *DynamicRegistrationTemplateModel) GetID() stringattr.Type {
	return m.ID
}

func (m *DynamicRegistrationTemplateModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *DynamicRegistrationTemplateModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}

func setInt64(n *intattr.Type, data map[string]any, key string) {
	if s, ok := data[key].(string); ok {
		if v, err := strconv.ParseInt(s, 10, 64); err == nil {
			*n = intattr.Value(v)
			return
		}
	}
	intattr.Set(n, data, key)
}
