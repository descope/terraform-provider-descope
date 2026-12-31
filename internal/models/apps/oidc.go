package apps

import (
	"context"
	"reflect"
	"slices"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/jsonattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var OIDCAppSchema = schema.Schema{
	MarkdownDescription: "Manages a single OIDC federated application where Descope acts as the identity provider. Trusted applications and service account roles can't be managed here yet: every update of this resource clears the ones set outside Terraform, without showing it in the plan.",
	Attributes:          OIDCAppAttributes,
}

var OIDCAppAttributes = map[string]schema.Attribute{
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

	"login_page_url":                      stringattr.Optional(),
	"claims":                              strlistattr.Default(),
	"force_authentication":                boolattr.Default(false),
	"backchannel_logout_url":              stringattr.Default(""),
	"logout_propagation":                  stringattr.Default("", stringvalidator.OneOf("", "allApps", "none")),
	"notify_on_force_logout":              boolattr.Default(false),
	"custom_idp_initiated_login_page_url": stringattr.Default(""),
	"client_id":                           stringattr.Optional(stringplanmodifier.RequiresReplace()),
	"client_secret":                       stringattr.SecretGenerated(true, stringplanmodifier.RequiresReplace()),
	"client_type":                         stringattr.Optional(stringvalidator.OneOf("", "confidential", "public")),
	"approved_redirect_urls":              strsetattr.Default(),
	"authorization_code_disabled":         boolattr.Default(false),
	"client_credentials_disabled":         boolattr.Default(false),
	"refresh_token_disabled":              boolattr.Default(false),
	"jwt_bearer_disabled":                 boolattr.Default(false),
	"device_code_disabled":                boolattr.Default(false),
	"force_pkce":                          boolattr.Default(false),
	"default_audience":                    stringattr.Default("", stringvalidator.OneOf("", "projectId", "clientId", "appId", "empty")),
	"trusted_apps_audience":               stringattr.Default("", stringvalidator.OneOf("", "projectId", "clientId", "appId", "empty")),
	"force_dpop":                          boolattr.Default(false),
	"no_scope_behavior":                   stringattr.Default("legacyNoScopePolicy"),
	"default_scopes":                      strsetattr.Default(),
	"jwt_bearer_settings":                 objattr.Default(OIDCAppJWTBearerSettingsDefault, OIDCAppJWTBearerSettingsAttributes),
	"session_settings":                    objattr.Default[OIDCAppSessionSettingsModel](nil, OIDCAppSessionSettingsAttributes),
	"mtls_client_auth_methods":            objattr.Optional[OIDCAppMTLSClientAuthMethodsModel](OIDCAppMTLSClientAuthMethodsAttributes, objectplanmodifier.UseStateForUnknown()),
	"well_known_customization":            objattr.Default(OIDCAppWellKnownCustomizationDefault, OIDCAppWellKnownCustomizationAttributes),
	"issuer":                              stringattr.Generated(),
	"discovery_url":                       stringattr.Generated(),
}

// Model

type OIDCAppModel struct {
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

	LoginPageURL                   stringattr.Type                                  `tfsdk:"login_page_url"`
	Claims                         strlistattr.Type                                 `tfsdk:"claims"`
	ForceAuthentication            boolattr.Type                                    `tfsdk:"force_authentication"`
	BackchannelLogoutURL           stringattr.Type                                  `tfsdk:"backchannel_logout_url"`
	LogoutPropagation              stringattr.Type                                  `tfsdk:"logout_propagation"`
	NotifyOnForceLogout            boolattr.Type                                    `tfsdk:"notify_on_force_logout"`
	CustomIDPInitiatedLoginPageURL stringattr.Type                                  `tfsdk:"custom_idp_initiated_login_page_url"`
	ClientID                       stringattr.Type                                  `tfsdk:"client_id"`
	ClientSecret                   stringattr.Type                                  `tfsdk:"client_secret"`
	ClientType                     stringattr.Type                                  `tfsdk:"client_type"`
	ApprovedRedirectURLs           strsetattr.Type                                  `tfsdk:"approved_redirect_urls"`
	AuthorizationCodeDisabled      boolattr.Type                                    `tfsdk:"authorization_code_disabled"`
	ClientCredentialsDisabled      boolattr.Type                                    `tfsdk:"client_credentials_disabled"`
	RefreshTokenDisabled           boolattr.Type                                    `tfsdk:"refresh_token_disabled"`
	JWTBearerDisabled              boolattr.Type                                    `tfsdk:"jwt_bearer_disabled"`
	DeviceCodeDisabled             boolattr.Type                                    `tfsdk:"device_code_disabled"`
	ForcePkce                      boolattr.Type                                    `tfsdk:"force_pkce"`
	DefaultAudience                stringattr.Type                                  `tfsdk:"default_audience"`
	TrustedAppsAudience            stringattr.Type                                  `tfsdk:"trusted_apps_audience"`
	ForceDpop                      boolattr.Type                                    `tfsdk:"force_dpop"`
	NoScopeBehavior                stringattr.Type                                  `tfsdk:"no_scope_behavior"`
	DefaultScopes                  strsetattr.Type                                  `tfsdk:"default_scopes"`
	JWTBearerSettings              objattr.Type[OIDCAppJWTBearerSettingsModel]      `tfsdk:"jwt_bearer_settings"`
	SessionSettings                objattr.Type[OIDCAppSessionSettingsModel]        `tfsdk:"session_settings"`
	MTLSClientAuthMethods          objattr.Type[OIDCAppMTLSClientAuthMethodsModel]  `tfsdk:"mtls_client_auth_methods"`
	WellKnownCustomization         objattr.Type[OIDCAppWellKnownCustomizationModel] `tfsdk:"well_known_customization"`
	Issuer                         stringattr.Type                                  `tfsdk:"issuer"`
	DiscoveryURL                   stringattr.Type                                  `tfsdk:"discovery_url"`
}

func (m *OIDCAppModel) Values(h *helpers.Handler) map[string]any {
	data := sharedAppValues(h, m.ID, m.Name, m.Description, m.Logo, m.DarkLogo, m.Disabled, m.CustomAttributes)
	strsetattr.Get(m.AssignedRoleIDs, data, "assignedRoleIds", h)
	stringattr.Get(m.LoginPageURL, data, "loginPageUrl")
	strlistattr.Get(m.Claims, data, "claims", h)
	boolattr.Get(m.ForceAuthentication, data, "forceAuthentication")
	stringattr.Get(m.BackchannelLogoutURL, data, "backChannelLogoutUrl")
	stringattr.Get(m.LogoutPropagation, data, "logoutPropagation")
	boolattr.Get(m.NotifyOnForceLogout, data, "notifyOnForceLogout")
	stringattr.Get(m.CustomIDPInitiatedLoginPageURL, data, "customIdpInitiatedLoginPageUrl")

	stringattr.Get(m.ClientID, data, "clientId")
	stringattr.Get(m.ClientSecret, data, "clientSecret")
	stringattr.Get(m.ClientType, data, "clientType")
	strsetattr.Get(m.ApprovedRedirectURLs, data, "approvedRedirectUrls", h)
	boolattr.Get(m.AuthorizationCodeDisabled, data, "authorizationCodeDisabled")
	boolattr.Get(m.ClientCredentialsDisabled, data, "clientCredentialsDisabled")
	boolattr.Get(m.RefreshTokenDisabled, data, "refreshTokenDisabled")
	boolattr.Get(m.JWTBearerDisabled, data, "jwtBearerDisabled")
	boolattr.Get(m.DeviceCodeDisabled, data, "deviceCodeDisabled")
	boolattr.Get(m.ForcePkce, data, "forcePkce")
	stringattr.Get(m.DefaultAudience, data, "defaultAudience")
	stringattr.Get(m.TrustedAppsAudience, data, "trustedAppsAudience")
	boolattr.Get(m.ForceDpop, data, "forceDpop")
	stringattr.Get(m.NoScopeBehavior, data, "noScopeBehavior")
	strsetattr.Get(m.DefaultScopes, data, "defaultScopes", h)
	objattr.Get(m.JWTBearerSettings, data, "jwtBearerSettings", h)
	oidcAppSessionSettingsValues(h, data, m.SessionSettings)
	if m.MTLSClientAuthMethods.IsSet() {
		objattr.Get(m.MTLSClientAuthMethods, data, "mtlsClientAuthMethods", h)
	}
	objattr.Get(m.WellKnownCustomization, data, "wellKnownCustomization", h)
	return data
}

func (m *OIDCAppModel) SetValues(h *helpers.Handler, data map[string]any) {
	setSharedAppValues(h, data, &m.ID, &m.Name, &m.Description, &m.Logo, &m.DarkLogo, &m.Disabled, &m.CustomAttributes, &m.CreatedTime)
	strsetattr.Set(&m.AssignedRoleIDs, data, "assignedRoleIds", h)
	if settings, ok := data["oidcSettings"].(map[string]any); ok {
		stringattr.Set(&m.LoginPageURL, settings, "loginPageUrl")
		strlistattr.Set(&m.Claims, settings, "claims", h)
		boolattr.Set(&m.ForceAuthentication, settings, "forceAuthentication")
		stringattr.Set(&m.BackchannelLogoutURL, settings, "backChannelLogoutUrl")
		stringattr.Set(&m.LogoutPropagation, settings, "logoutPropagation")
		boolattr.Set(&m.NotifyOnForceLogout, settings, "notifyOnForceLogout")
		stringattr.Set(&m.CustomIDPInitiatedLoginPageURL, settings, "customIdpInitiatedLoginPageUrl")

		// The read returns an empty clientId for server-generated clients until a client_type is set, so it's only adopted when the state has no value.
		if m.ClientID.IsNull() || m.ClientID.IsUnknown() {
			stringattr.Set(&m.ClientID, settings, "clientId")
		}
		// The read always blanks the clientSecret, so the create-time value in the state is kept.
		stringattr.Set(&m.ClientSecret, settings, "clientSecret", stringattr.SkipIfAlreadySet)
		stringattr.SetDefault(&m.ClientType, settings, "clientType", "")
		strsetattr.Set(&m.ApprovedRedirectURLs, settings, "approvedRedirectUrls", h)
		boolattr.Set(&m.AuthorizationCodeDisabled, settings, "authorizationCodeDisabled")
		boolattr.Set(&m.ClientCredentialsDisabled, settings, "clientCredentialsDisabled")
		boolattr.Set(&m.RefreshTokenDisabled, settings, "refreshTokenDisabled")
		boolattr.Set(&m.JWTBearerDisabled, settings, "jwtBearerDisabled")
		boolattr.Set(&m.DeviceCodeDisabled, settings, "deviceCodeDisabled")
		boolattr.Set(&m.ForcePkce, settings, "forcePkce")
		stringattr.Set(&m.DefaultAudience, settings, "defaultAudience")
		stringattr.Set(&m.TrustedAppsAudience, settings, "trustedAppsAudience")
		boolattr.SetDefault(&m.ForceDpop, settings, "forceDpop", false)
		stringattr.SetDefault(&m.NoScopeBehavior, settings, "noScopeBehavior", "legacyNoScopePolicy")
		strsetattr.Set(&m.DefaultScopes, settings, "defaultScopes", h)
		setOIDCAppObject(h, settings, "jwtBearerSettings", &m.JWTBearerSettings)
		setOIDCAppSessionSettings(h, settings, &m.SessionSettings)
		setOIDCAppMTLSClientAuthMethods(h, settings, &m.MTLSClientAuthMethods)
		setOIDCAppObject(h, settings, "wellKnownCustomization", &m.WellKnownCustomization)
		stringattr.Set(&m.Issuer, settings, "issuer")
		stringattr.Set(&m.DiscoveryURL, settings, "discoveryUrl")
	}
}

func (m *OIDCAppModel) ModifyPlan(h *helpers.Handler, config, state *OIDCAppModel) {
	if config.ID.IsNull() {
		m.validateDefaultApp(h, state.ID)
	}
	restored := *m
	restored.JWTBearerSettings = stateWhenOnlyComputedUnknown(h, config.JWTBearerSettings, m.JWTBearerSettings, state.JWTBearerSettings)
	restored.MTLSClientAuthMethods = stateWhenOnlyComputedUnknown(h, config.MTLSClientAuthMethods, m.MTLSClientAuthMethods, state.MTLSClientAuthMethods)
	if reflect.DeepEqual(&restored, state) {
		*m = restored
	} else {
		m.Issuer, m.DiscoveryURL = types.StringUnknown(), types.StringUnknown()
	}
	// the backend materializes a client_secret and a client_id when an app without them is switched to a modern client type
	if config.ClientID.IsNull() && state.ClientID.ValueString() == "" && (m.ClientType.IsUnknown() || m.ClientType.ValueString() != "") {
		m.ClientID = types.StringUnknown()
	}
	if !config.ClientSecret.IsNull() || state.ClientSecret.ValueString() != "" {
		return // existing secrets never change on update
	}
	if m.ClientType.IsUnknown() || m.ClientType.ValueString() == "confidential" {
		m.ClientSecret = types.StringUnknown()
	}
}

func stateWhenOnlyComputedUnknown[T any](h *helpers.Handler, config, plan, state objattr.Type[T]) objattr.Type[T] {
	if !state.IsSet() {
		return plan
	}
	configValue, configErr := config.ToTerraformValue(h.Ctx)
	planValue, planErr := plan.ToTerraformValue(h.Ctx)
	stateValue, stateErr := state.ToTerraformValue(h.Ctx)
	if configErr != nil || planErr != nil || stateErr != nil || !configValue.IsFullyKnown() {
		return plan
	}
	diffs, err := planValue.Diff(stateValue)
	if err != nil || slices.ContainsFunc(diffs, func(d tftypes.ValueDiff) bool { return d.Value1 == nil || d.Value1.IsKnown() }) {
		return plan
	}
	return state
}

const (
	DefaultOIDCAppID          = "descope-default-oidc"
	defaultOIDCAppName        = "OIDC default application"
	defaultOIDCAppDescription = "Default OIDC APP"
)

func (m *OIDCAppModel) Validate(h *helpers.Handler) {
	m.validateDefaultApp(h, m.ID)
	if m.JWTBearerSettings.IsSet() {
		helpers.Require(m.JWTBearerSettings.ToObject(h.Ctx)).Validate(h)
	}
	if m.WellKnownCustomization.IsSet() {
		helpers.Require(m.WellKnownCustomization.ToObject(h.Ctx)).Validate(h)
	}
}

func (m *OIDCAppModel) validateDefaultApp(h *helpers.Handler, id stringattr.Type) {
	if helpers.HasUnknownValues(id) || id.ValueString() != DefaultOIDCAppID {
		return
	}
	if !helpers.HasUnknownValues(m.Name) && m.Name.ValueString() != defaultOIDCAppName {
		h.Invalid("The name of the built-in default OIDC application cannot be changed, so it must be set to %q", defaultOIDCAppName)
	}
	if !helpers.HasUnknownValues(m.Description) && m.Description.ValueString() != defaultOIDCAppDescription {
		h.Invalid("The description of the built-in default OIDC application cannot be changed, so it must be set to %q", defaultOIDCAppDescription)
	}
	if !helpers.HasUnknownValues(m.Disabled) && m.Disabled.ValueBool() {
		h.Invalid("The built-in default OIDC application cannot be disabled")
	}
}

func (m *OIDCAppModel) DeletionProtectionDefault(_ context.Context) bool {
	return true
}

func (m *OIDCAppModel) GetID() stringattr.Type {
	return m.ID
}

func (m *OIDCAppModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *OIDCAppModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}
