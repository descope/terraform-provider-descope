package apps_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/intattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/jsonattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/setattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/apps"
	"github.com/descope/terraform-provider-descope/internal/models/settings"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func newOIDCAppModel(t *testing.T) *apps.OIDCAppModel {
	t.Helper()
	ctx := context.Background()
	objType, ok := apps.OIDCAppSchema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	values := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	m := &apps.OIDCAppModel{}
	require.Empty(t, (tfsdk.State{Schema: apps.OIDCAppSchema, Raw: tftypes.NewValue(objType, values)}).Get(ctx, m))
	m.CustomAttributes = jsonattr.Value("{}")
	m.JWTBearerSettings = objattr.Value(apps.OIDCAppJWTBearerSettingsDefault)
	m.WellKnownCustomization = objattr.Value(apps.OIDCAppWellKnownCustomizationDefault)
	return m
}

func newHandler() *helpers.Handler {
	return helpers.NewHandler(context.Background(), &diag.Diagnostics{})
}

func newMTLSCredential(name string) *apps.OIDCAppMTLSCredentialModel {
	return &apps.OIDCAppMTLSCredentialModel{ID: stringattr.Value(""), Name: stringattr.Value(name), SubjectDN: stringattr.Value(""), PEM: stringattr.Value("pem"), CreatedAt: intattr.Value(0), Thumbprint: types.StringUnknown()}
}

func TestOIDCAppOmittedSettings(t *testing.T) {
	h := newHandler()
	m := newOIDCAppModel(t)

	data := m.Values(h)
	require.Equal(t, map[string]any{}, data["customAttributes"])
	require.Equal(t, map[string]any{"enabled": false, "refreshTokenExpirationUnit": "minutes", "sessionTokenExpirationUnit": "minutes", "keySessionTokenExpirationUnit": "minutes"}, data["sessionSettings"])
	require.Equal(t, map[string]any{"issuers": map[string]any{}, "jwtBearerGrantTypeAudienceToUse": "request", "jwtBearerGrantTypeScopeToUse": "request", "jwtBearerGrantTypeCustomClaimsToUse": ""}, data["jwtBearerSettings"])
	require.NotContains(t, data, "mtlsClientAuthMethods")

	m.SetValues(h, map[string]any{"oidcSettings": map[string]any{
		"jwtBearerSettings":     map[string]any{"issuers": map[string]any{}, "jwtBearerGrantTypeAudienceToUse": ""},
		"sessionSettings":       map[string]any{"enabled": false, "refreshTokenExpiration": 4.0, "refreshTokenExpirationUnit": "weeks"},
		"mtlsClientAuthMethods": map[string]any{"tlsClientAuth": nil, "selfSignedTlsClientAuth": map[string]any{"credentials": []any{}}},
	}})
	require.False(t, h.Diagnostics.HasError())
	require.True(t, m.JWTBearerSettings.Equal(objattr.Value(apps.OIDCAppJWTBearerSettingsDefault)))
	require.True(t, m.WellKnownCustomization.Equal(objattr.Value(apps.OIDCAppWellKnownCustomizationDefault)))
	require.True(t, m.SessionSettings.IsNull())
	require.True(t, m.MTLSClientAuthMethods.IsNull())
	require.Equal(t, "{}", m.CustomAttributes.ValueString())
	require.Equal(t, "legacyNoScopePolicy", m.NoScopeBehavior.ValueString())
}

func TestOIDCAppJWTBearerIssuers(t *testing.T) {
	h := newHandler()
	m := newOIDCAppModel(t)
	settings := *apps.OIDCAppJWTBearerSettingsDefault
	settings.Issuers = listattr.Value([]*apps.OIDCAppJWTBearerIssuerModel{
		{Issuer: stringattr.Value("https://b.example.com"), JWKSURI: types.StringUnknown(), SignAlgorithm: stringattr.Value("RS256")},
		{Issuer: stringattr.Value("https://a.example.com"), JWKSURI: stringattr.Value("https://a.example.com/keys")},
	})
	m.JWTBearerSettings = objattr.Value(&settings)

	sent, ok := m.Values(h)["jwtBearerSettings"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, map[string]any{
		"https://b.example.com": map[string]any{"signAlgorithm": "RS256"},
		"https://a.example.com": map[string]any{"jwksUri": "https://a.example.com/keys"},
	}, sent["issuers"])

	m.SetValues(h, map[string]any{"oidcSettings": map[string]any{"jwtBearerSettings": map[string]any{"issuers": map[string]any{
		"https://a.example.com": map[string]any{"jwksUri": "https://a.example.com/keys"},
		"https://0.example.com": map[string]any{"jwksUri": "https://0.example.com/keys"},
		"https://b.example.com": map[string]any{"jwksUri": "https://b.example.com/found", "signAlgorithm": "RS256"},
	}}}})
	stored, diags := m.JWTBearerSettings.ToObject(context.Background())
	require.False(t, diags.HasError())
	found := [][]string{}
	for issuer := range listattr.Iterator(stored.Issuers, h) {
		found = append(found, []string{issuer.Issuer.ValueString(), issuer.JWKSURI.ValueString(), issuer.SignAlgorithm.ValueString()})
	}
	require.Equal(t, [][]string{
		{"https://b.example.com", "https://b.example.com/found", "RS256"},
		{"https://a.example.com", "https://a.example.com/keys", ""},
		{"https://0.example.com", "https://0.example.com/keys", ""},
	}, found)
}

func TestOIDCAppMTLSClientAuthMethods(t *testing.T) {
	h := newHandler()
	m := newOIDCAppModel(t)
	m.MTLSClientAuthMethods = objattr.Value(&apps.OIDCAppMTLSClientAuthMethodsModel{
		TLSClientAuth:           listattr.Empty[apps.OIDCAppMTLSCredentialModel](),
		SelfSignedTLSClientAuth: listattr.Value([]*apps.OIDCAppMTLSCredentialModel{newMTLSCredential("client")}),
	})
	credential := map[string]any{"id": "", "name": "client", "subjectDn": "", "pem": "pem", "createdAt": int64(0)}
	require.Equal(t, map[string]any{"selfSignedTlsClientAuth": map[string]any{"credentials": []any{credential}}}, m.Values(h)["mtlsClientAuthMethods"])

	read := map[string]any{"name": "client", "pem": "pem", "thumbprint": "print"}
	m.SetValues(h, map[string]any{"oidcSettings": map[string]any{"mtlsClientAuthMethods": map[string]any{"selfSignedTlsClientAuth": map[string]any{"credentials": []any{read}}}}})
	methods, diags := m.MTLSClientAuthMethods.ToObject(context.Background())
	require.False(t, diags.HasError())
	require.Len(t, methods.SelfSignedTLSClientAuth.Elements(), 1)
	for c := range listattr.Iterator(methods.SelfSignedTLSClientAuth, h) {
		require.Equal(t, "print", c.Thumbprint.ValueString())
	}

	m.MTLSClientAuthMethods = objattr.Value(&apps.OIDCAppMTLSClientAuthMethodsModel{
		TLSClientAuth:           listattr.Empty[apps.OIDCAppMTLSCredentialModel](),
		SelfSignedTLSClientAuth: listattr.Empty[apps.OIDCAppMTLSCredentialModel](),
	})
	require.Equal(t, map[string]any{}, m.Values(h)["mtlsClientAuthMethods"])
	m.SetValues(h, map[string]any{"oidcSettings": map[string]any{}})
	require.True(t, m.MTLSClientAuthMethods.IsSet())
}

func TestOIDCAppDuplicateJWTBearerIssuers(t *testing.T) {
	issuers := func(names ...types.String) *apps.OIDCAppModel {
		models := []*apps.OIDCAppJWTBearerIssuerModel{}
		for _, name := range names {
			models = append(models, &apps.OIDCAppJWTBearerIssuerModel{Issuer: name})
		}
		m := newOIDCAppModel(t)
		m.JWTBearerSettings = objattr.Value(&apps.OIDCAppJWTBearerSettingsModel{Issuers: listattr.Value(models)})
		return m
	}
	a, b := types.StringValue("https://a.example.com"), types.StringValue("https://b.example.com")
	requireDuplicateError(t, issuers(a, b, a), `"https://a.example.com"`)
	requireNoDuplicateError(t, issuers(a, b))

	h := newHandler()
	issuers(types.StringUnknown(), types.StringUnknown()).Validate(h)
	require.Empty(t, *h.Diagnostics)
}

func TestOIDCAppDuplicateRemovedValues(t *testing.T) {
	removed := func(fields ...types.String) *apps.OIDCAppModel {
		models := []*settings.WellKnownRemovedValuesModel{}
		for i, field := range fields {
			models = append(models, &settings.WellKnownRemovedValuesModel{Field: field, FieldValues: strsetattr.Value([]string{strconv.Itoa(i)})})
		}
		customization := *apps.OIDCAppWellKnownCustomizationDefault
		customization.RemovedValues = setattr.Value(models)
		m := newOIDCAppModel(t)
		m.WellKnownCustomization = objattr.Value(&customization)
		return m
	}
	grants, claims := types.StringValue("grant_types_supported"), types.StringValue("claims_supported")
	requireDuplicateError(t, removed(grants, claims, grants), `"grant_types_supported"`)
	requireNoDuplicateError(t, removed(grants, claims))

	h := newHandler()
	removed(types.StringUnknown(), types.StringUnknown()).Validate(h)
	require.Empty(t, *h.Diagnostics)
}

func requireDuplicateError(t *testing.T, m *apps.OIDCAppModel, detail string) {
	t.Helper()
	for _, check := range []func(h *helpers.Handler){m.Validate, func(h *helpers.Handler) { m.Values(h) }} {
		h := newHandler()
		check(h)
		require.Len(t, h.Diagnostics.Errors(), 1)
		require.Contains(t, h.Diagnostics.Errors()[0].Detail(), detail)
	}
}

func requireNoDuplicateError(t *testing.T, m *apps.OIDCAppModel) {
	t.Helper()
	h := newHandler()
	m.Validate(h)
	m.Values(h)
	require.Empty(t, *h.Diagnostics)
}
