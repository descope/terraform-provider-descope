package apps

import (
	"maps"
	"slices"

	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var OIDCAppJWTBearerSettingsAttributes = map[string]schema.Attribute{
	"issuers":              listattr.Default[OIDCAppJWTBearerIssuerModel](OIDCAppJWTBearerIssuerAttributes),
	"audience_to_use":      stringattr.Default("request"),
	"scope_to_use":         stringattr.Default("request"),
	"custom_claims_to_use": stringattr.Default(""),
}

var OIDCAppJWTBearerSettingsDefault = &OIDCAppJWTBearerSettingsModel{
	Issuers:           listattr.Empty[OIDCAppJWTBearerIssuerModel](),
	AudienceToUse:     stringattr.Value("request"),
	ScopeToUse:        stringattr.Value("request"),
	CustomClaimsToUse: stringattr.Value(""),
}

type OIDCAppJWTBearerSettingsModel struct {
	Issuers           listattr.Type[OIDCAppJWTBearerIssuerModel] `tfsdk:"issuers"`
	AudienceToUse     stringattr.Type                            `tfsdk:"audience_to_use"`
	ScopeToUse        stringattr.Type                            `tfsdk:"scope_to_use"`
	CustomClaimsToUse stringattr.Type                            `tfsdk:"custom_claims_to_use"`
}

func (m *OIDCAppJWTBearerSettingsModel) Values(h *helpers.Handler) map[string]any {
	m.Validate(h)
	issuers := map[string]any{}
	for issuer := range listattr.Iterator(m.Issuers, h) {
		issuers[issuer.Issuer.ValueString()] = issuer.Values(h)
	}
	data := map[string]any{"issuers": issuers}
	stringattr.Get(m.AudienceToUse, data, "jwtBearerGrantTypeAudienceToUse")
	stringattr.Get(m.ScopeToUse, data, "jwtBearerGrantTypeScopeToUse")
	stringattr.Get(m.CustomClaimsToUse, data, "jwtBearerGrantTypeCustomClaimsToUse")
	return data
}

func (m *OIDCAppJWTBearerSettingsModel) SetValues(h *helpers.Handler, data map[string]any) {
	stored, _ := data["issuers"].(map[string]any)
	remaining := maps.Clone(stored)
	issuers := []any{}
	add := func(name string) {
		if values, ok := remaining[name].(map[string]any); ok {
			issuer := maps.Clone(values)
			issuer["issuer"] = name
			issuers = append(issuers, issuer)
			delete(remaining, name)
		}
	}
	for issuer := range listattr.Iterator(m.Issuers, h) {
		add(issuer.Issuer.ValueString())
	}
	for _, name := range slices.Sorted(maps.Keys(remaining)) {
		add(name)
	}
	listattr.Set(&m.Issuers, map[string]any{"issuers": issuers}, "issuers", h)

	m.AudienceToUse, m.ScopeToUse = stringattr.Value("request"), stringattr.Value("request")
	stringattr.SetDefault(&m.AudienceToUse, data, "jwtBearerGrantTypeAudienceToUse", "request")
	stringattr.SetDefault(&m.ScopeToUse, data, "jwtBearerGrantTypeScopeToUse", "request")
	setStringOrEmpty(&m.CustomClaimsToUse, data, "jwtBearerGrantTypeCustomClaimsToUse")
}

func (m *OIDCAppJWTBearerSettingsModel) Validate(h *helpers.Handler) {
	seen := map[string]bool{}
	for issuer := range listattr.Iterator(m.Issuers, h) {
		if helpers.HasUnknownValues(issuer.Issuer) {
			continue
		}
		name := issuer.Issuer.ValueString()
		if seen[name] {
			h.Invalid("The issuers attribute in jwt_bearer_settings has more than one entry for the issuer %q", name)
		}
		seen[name] = true
	}
}

// Issuer

var OIDCAppJWTBearerIssuerAttributes = map[string]schema.Attribute{
	"issuer":                 stringattr.Required(),
	"jwks_uri":               schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{stringattr.NonEmptyValidator, stringattr.URLValidator}},
	"sign_algorithm":         stringattr.Default(""),
	"user_info_uri":          stringattr.Default("", stringattr.URLValidator),
	"external_id_field_name": stringattr.Default(""),
}

type OIDCAppJWTBearerIssuerModel struct {
	Issuer              stringattr.Type `tfsdk:"issuer"`
	JWKSURI             stringattr.Type `tfsdk:"jwks_uri"`
	SignAlgorithm       stringattr.Type `tfsdk:"sign_algorithm"`
	UserInfoURI         stringattr.Type `tfsdk:"user_info_uri"`
	ExternalIDFieldName stringattr.Type `tfsdk:"external_id_field_name"`
}

func (m *OIDCAppJWTBearerIssuerModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.JWKSURI, data, "jwksUri")
	stringattr.Get(m.SignAlgorithm, data, "signAlgorithm")
	stringattr.Get(m.UserInfoURI, data, "userInfoUri")
	stringattr.Get(m.ExternalIDFieldName, data, "externalIdFieldName")
	return data
}

func (m *OIDCAppJWTBearerIssuerModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.Issuer, data, "issuer")
	setStringOrEmpty(&m.JWKSURI, data, "jwksUri")
	setStringOrEmpty(&m.SignAlgorithm, data, "signAlgorithm")
	setStringOrEmpty(&m.UserInfoURI, data, "userInfoUri")
	setStringOrEmpty(&m.ExternalIDFieldName, data, "externalIdFieldName")
}
