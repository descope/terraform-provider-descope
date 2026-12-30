package outboundapp

import (
	"regexp"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strmapattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/types/valuesettype"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var OutboundAppSchema = schema.Schema{
	MarkdownDescription: "Manages a custom outbound application in a Descope project. Outbound applications let Descope hold and refresh a third party OAuth token on behalf of a user or a tenant, so an application can call that provider's API without implementing the OAuth flow itself.",
	Attributes:          OutboundAppAttributes,
}

var idValidator = stringvalidator.RegexMatches(regexp.MustCompile(`^[a-z0-9-]{1,30}$`), "must be 1 to 30 lowercase letters, digits or hyphens")

var OutboundAppAttributes = map[string]schema.Attribute{
	"id":         stringattr.Optional(idValidator, stringplanmodifier.RequiresReplace()),
	"project_id": stringattr.Required(stringplanmodifier.RequiresReplace()),

	"name":        stringattr.Required(stringattr.StandardLenValidator),
	"description": stringattr.Default("", stringattr.StandardLenValidator),
	"logo":        stringattr.Default(""),
	"app_type":    stringattr.Default("oauth", stringvalidator.OneOf("oauth", "apikey")),

	"client_id":     stringattr.Default("", stringattr.StandardLenValidator),
	"client_secret": stringattr.SecretOptional(stringattr.NonEmptyValidator),
	"use_dcr":       boolattr.Default(false),
	"dcr_url":       stringattr.Default("", stringattr.URLValidator),

	"discovery_url":                   stringattr.Default("", stringattr.StandardLenValidator),
	"authorization_url":               stringattr.Default("", stringattr.StandardLenValidator),
	"authorization_url_params":        strmapattr.Default(stringvalidator.LengthAtMost(4096), mapvalidator.NoNullValues()),
	"token_url":                       stringattr.Default("", stringattr.StandardLenValidator),
	"token_url_params":                strmapattr.Default(stringvalidator.LengthAtMost(4096), mapvalidator.NoNullValues()),
	"token_endpoint_auth_method":      stringattr.Default(""),
	"token_endpoint_auth_signing_alg": stringattr.Default(""),
	"revocation_url":                  stringattr.Default("", stringattr.StandardLenValidator),

	"default_scopes":       strsetattr.Default(stringattr.StandardLenValidator),
	"default_redirect_url": stringattr.Default("", stringattr.URLValidator),
	"callback_domain":      stringattr.Default("", stringattr.StandardLenValidator),

	"pkce":        boolattr.Default(false),
	"use_nonce":   boolattr.Default(false),
	"access_type": stringattr.Default("", stringvalidator.OneOf("", "offline", "online")),
	"prompt":      strsetattr.Default(setvalidator.ValueStringsAre(stringvalidator.OneOf("none", "login", "consent", "select_account"))),
}

type OutboundAppModel struct {
	ID        stringattr.Type `tfsdk:"id"`
	ProjectID stringattr.Type `tfsdk:"project_id"`

	Name        stringattr.Type `tfsdk:"name"`
	Description stringattr.Type `tfsdk:"description"`
	Logo        stringattr.Type `tfsdk:"logo"`
	AppType     stringattr.Type `tfsdk:"app_type"`

	ClientID     stringattr.Type `tfsdk:"client_id"`
	ClientSecret stringattr.Type `tfsdk:"client_secret"`
	UseDCR       boolattr.Type   `tfsdk:"use_dcr"`
	DCRURL       stringattr.Type `tfsdk:"dcr_url"`

	DiscoveryURL                stringattr.Type `tfsdk:"discovery_url"`
	AuthorizationURL            stringattr.Type `tfsdk:"authorization_url"`
	AuthorizationURLParams      strmapattr.Type `tfsdk:"authorization_url_params"`
	TokenURL                    stringattr.Type `tfsdk:"token_url"`
	TokenURLParams              strmapattr.Type `tfsdk:"token_url_params"`
	TokenEndpointAuthMethod     stringattr.Type `tfsdk:"token_endpoint_auth_method"`
	TokenEndpointAuthSigningAlg stringattr.Type `tfsdk:"token_endpoint_auth_signing_alg"`
	RevocationURL               stringattr.Type `tfsdk:"revocation_url"`

	DefaultScopes      strsetattr.Type `tfsdk:"default_scopes"`
	DefaultRedirectURL stringattr.Type `tfsdk:"default_redirect_url"`
	CallbackDomain     stringattr.Type `tfsdk:"callback_domain"`

	Pkce       boolattr.Type   `tfsdk:"pkce"`
	UseNonce   boolattr.Type   `tfsdk:"use_nonce"`
	AccessType stringattr.Type `tfsdk:"access_type"`
	Prompt     strsetattr.Type `tfsdk:"prompt"`
}

func (m *OutboundAppModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.ID, data, "id")
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Description, data, "description")
	stringattr.Get(m.Logo, data, "logo")
	stringattr.Get(m.AppType, data, "appType")
	stringattr.Get(m.ClientID, data, "clientId")
	stringattr.Get(m.ClientSecret, data, "clientSecret")
	boolattr.Get(m.UseDCR, data, "useDcr")
	stringattr.Get(m.DCRURL, data, "dcrUrl")
	stringattr.Get(m.DiscoveryURL, data, "discoveryUrl")
	stringattr.Get(m.AuthorizationURL, data, "authorizationUrl")
	strmapattr.GetKeyValueList(m.AuthorizationURLParams, data, "authorizationUrlParams", h)
	stringattr.Get(m.TokenURL, data, "tokenUrl")
	strmapattr.GetKeyValueList(m.TokenURLParams, data, "tokenUrlParams", h)
	stringattr.Get(m.TokenEndpointAuthMethod, data, "tokenEndpointAuthMethod")
	stringattr.Get(m.TokenEndpointAuthSigningAlg, data, "tokenEndpointAuthSigningAlg")
	stringattr.Get(m.RevocationURL, data, "revocationUrl")
	strsetattr.Get(m.DefaultScopes, data, "defaultScopes", h)
	stringattr.Get(m.DefaultRedirectURL, data, "defaultRedirectUrl")
	stringattr.Get(m.CallbackDomain, data, "callbackDomain")
	boolattr.Get(m.Pkce, data, "pkce")
	boolattr.Get(m.UseNonce, data, "useNonce")
	stringattr.Get(m.AccessType, data, "accessType")
	strsetattr.Get(m.Prompt, data, "prompt", h)
	return data
}

func (m *OutboundAppModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Name, data, "name")
	stringattr.Set(&m.Description, data, "description")
	stringattr.Set(&m.Logo, data, "logo")
	stringattr.Set(&m.AppType, data, "appType")
	stringattr.Set(&m.ClientID, data, "clientId")
	stringattr.Set(&m.ClientSecret, data, "clientSecret", stringattr.SkipIfAlreadySet)
	boolattr.Set(&m.UseDCR, data, "useDcr")
	stringattr.Set(&m.DCRURL, data, "dcrUrl")
	stringattr.Set(&m.DiscoveryURL, data, "discoveryUrl")
	stringattr.Set(&m.AuthorizationURL, data, "authorizationUrl")
	strmapattr.SetKeyValueList(&m.AuthorizationURLParams, data, "authorizationUrlParams", h)
	stringattr.Set(&m.TokenURL, data, "tokenUrl")
	strmapattr.SetKeyValueList(&m.TokenURLParams, data, "tokenUrlParams", h)
	stringattr.Set(&m.TokenEndpointAuthMethod, data, "tokenEndpointAuthMethod")
	stringattr.Set(&m.TokenEndpointAuthSigningAlg, data, "tokenEndpointAuthSigningAlg")
	stringattr.Set(&m.RevocationURL, data, "revocationUrl")
	strsetattr.Set(&m.DefaultScopes, data, "defaultScopes", h)
	stringattr.Set(&m.DefaultRedirectURL, data, "defaultRedirectUrl")
	stringattr.Set(&m.CallbackDomain, data, "callbackDomain")
	boolattr.Set(&m.Pkce, data, "pkce")
	boolattr.Set(&m.UseNonce, data, "useNonce")
	stringattr.Set(&m.AccessType, data, "accessType")
	strsetattr.Set(&m.Prompt, data, "prompt", h)
}

func (m *OutboundAppModel) Validate(h *helpers.Handler) {
	if m.UseDCR.IsUnknown() {
		return
	}
	if !m.UseDCR.ValueBool() {
		if m.DCRURL.ValueString() != "" {
			h.Conflict("The dcr_url field cannot be used unless use_dcr is set to true")
		}
		return
	}
	if !m.DCRURL.IsUnknown() && m.DCRURL.ValueString() == "" {
		h.Missing("The dcr_url field is required when use_dcr is set to true")
	}
	if m.AppType.ValueString() == "apikey" {
		h.Conflict("The use_dcr field cannot be used when app_type is set to 'apikey'")
	}
}

func (m *OutboundAppModel) ModifyPlan(h *helpers.Handler, config, state *OutboundAppModel) {
	if !m.UseDCR.ValueBool() {
		return
	}
	if state.ID.IsNull() || !m.ID.Equal(state.ID) {
		if !config.ClientID.IsNull() || !config.ClientSecret.IsNull() || !config.AuthorizationURL.IsNull() || !config.TokenURL.IsNull() || !config.RevocationURL.IsNull() || !config.DefaultScopes.IsNull() || !config.Pkce.IsNull() {
			h.Conflict("The client_id, client_secret, authorization_url, token_url, revocation_url, default_scopes and pkce fields cannot be set when creating an outbound app with use_dcr, as they are filled in by dynamic client registration")
			return
		}
		m.ClientID = types.StringUnknown()
		m.AuthorizationURL = types.StringUnknown()
		m.TokenURL = types.StringUnknown()
		m.RevocationURL = types.StringUnknown()
		m.DefaultScopes = valuesettype.NewUnknownValue[types.String](h.Ctx)
		m.Pkce = types.BoolUnknown()
		return
	}
	if !state.UseDCR.ValueBool() || (!m.DCRURL.IsUnknown() && !m.DCRURL.Equal(state.DCRURL)) {
		h.Invalid("Dynamic client registration only happens when an outbound app is created, so use_dcr cannot be enabled and dcr_url cannot be changed on an existing outbound app. Create a new outbound app instead.")
		return
	}
	if config.ClientID.IsNull() {
		m.ClientID = state.ClientID
	}
	if config.AuthorizationURL.IsNull() {
		m.AuthorizationURL = state.AuthorizationURL
	}
	if config.TokenURL.IsNull() {
		m.TokenURL = state.TokenURL
	}
	if config.RevocationURL.IsNull() {
		m.RevocationURL = state.RevocationURL
	}
	if config.DefaultScopes.IsNull() {
		m.DefaultScopes = state.DefaultScopes
	}
	if config.Pkce.IsNull() {
		m.Pkce = state.Pkce
	}
}

func (m *OutboundAppModel) GetID() stringattr.Type {
	return m.ID
}

func (m *OutboundAppModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *OutboundAppModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}
