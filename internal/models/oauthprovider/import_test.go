package oauthprovider

import (
	"context"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strmapattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestSetValuesLeavesIDUntouched(t *testing.T) {
	var diags diag.Diagnostics
	handler := helpers.NewHandler(context.Background(), &diags)

	model := &OAuthProviderModel{ID: stringattr.Value("google")}
	model.SetValues(handler, map[string]any{"id": "google", "enabled": true, "clientId": "cid"})

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags.Errors())
	}
	if actual := model.ID.ValueString(); actual != "google" {
		t.Errorf("id was overwritten with %q", actual)
	}
	if actual := model.ClientID.ValueString(); actual != "cid" {
		t.Errorf("client_id is %q, expected %q", actual, "cid")
	}
}

func TestValuesRunsResolvedValidation(t *testing.T) {
	var diags diag.Diagnostics
	handler := helpers.NewHandler(context.Background(), &diags)

	model := &OAuthProviderModel{ID: stringattr.Value("google"), Scopes: strlistattr.Value([]string{"email"}),
		Prompts: strlistattr.Value(nil), AllowedGrantTypes: strlistattr.Value(nil), AuthURLAdditionalParams: strmapattr.Empty()}
	model.Values(handler)
	if !diags.HasError() {
		t.Fatalf("expected scopes without credentials to fail on a system provider")
	}

	diags = diag.Diagnostics{}
	handler = helpers.NewHandler(context.Background(), &diags)
	model.ClientID = stringattr.Value("cid")
	model.ClientSecret = stringattr.Value("secret")
	model.Values(handler)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags.Errors())
	}
}

func TestSystemCasingValidator(t *testing.T) {
	for _, test := range []struct {
		value string
		valid bool
	}{
		{"google", true},
		{"apple", true},
		{"my-custom-provider", true},
		{"My Custom Provider", true}, // custom names keep their casing
		{"Google", false},
		{"GOOGLE", false},
		{"Apple", false},
	} {
		req := validator.StringRequest{
			Path:        path.Root("id"),
			ConfigValue: types.StringValue(test.value),
		}
		resp := &validator.StringResponse{}
		systemCasingValidator{}.ValidateString(context.Background(), req, resp)

		if valid := !resp.Diagnostics.HasError(); valid != test.valid {
			t.Errorf("id %q: valid is %v, expected %v", test.value, valid, test.valid)
		}
	}
}

func newOIDCModel(id string) *OAuthProviderModel {
	return &OAuthProviderModel{
		ID:                        stringattr.Value(id),
		ClientID:                  stringattr.Value("cid"),
		ClientSecret:              stringattr.Value("secret"),
		Prompts:                   strlistattr.Value(nil),
		AllowedGrantTypes:         strlistattr.Value([]string{"authorization_code"}),
		Scopes:                    strlistattr.Value(nil),
		ClaimMapping:              strmapattr.Empty(),
		ClientAssertionSigningAlg: stringattr.Value("RS512"),
		StrictOIDCValidation:      boolattr.Value(true),
		AuthURLAdditionalParams:   strmapattr.Value(map[string]string{"acr_values": "AAL3_ANY"}),
	}
}

func TestValuesOIDCAttributes(t *testing.T) {
	var diags diag.Diagnostics
	handler := helpers.NewHandler(context.Background(), &diags)

	model := newOIDCModel("custom")
	model.AuthorizationEndpoint = stringattr.Value("https://example.com/authorize")
	model.TokenEndpoint = stringattr.Value("https://example.com/token")
	model.UserInfoEndpoint = stringattr.Value("https://example.com/userinfo")
	model.SignAlgorithm = stringattr.Value("ES256")
	data := model.Values(handler)
	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags.Errors())
	require.Equal(t, "RS512", data["clientAssertionSigningAlg"])
	require.Equal(t, true, data["strictOIDCValidation"])
	require.Equal(t, "ES256", data["signAlgorithm"])
	require.Equal(t, map[string]string{"acr_values": "AAL3_ANY"}, data["authUrlAdditionalParams"])

	model.AuthURLAdditionalParams = strmapattr.Empty()
	require.Equal(t, map[string]string{}, model.Values(handler)["authUrlAdditionalParams"])
}

func TestValuesSystemProviderSignAlgorithm(t *testing.T) {
	var diags diag.Diagnostics
	handler := helpers.NewHandler(context.Background(), &diags)

	model := newOIDCModel("google")
	model.SignAlgorithm = stringattr.Value("")
	data := model.Values(handler)
	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags.Errors())
	require.NotContains(t, data, "signAlgorithm")

	model.SignAlgorithm = stringattr.Value("RS256")
	model.Validate(handler)
	require.Len(t, diags.Errors(), 1)
	require.Contains(t, diags.Errors()[0].Detail(), "sign_algorithm attribute is reserved")
}

func TestSetValuesOIDCAttributes(t *testing.T) {
	var diags diag.Diagnostics
	handler := helpers.NewHandler(context.Background(), &diags)

	model := &OAuthProviderModel{}
	model.SetValues(handler, map[string]any{
		"id":                        "custom",
		"clientAssertionSigningAlg": "RS512",
		"strictOIDCValidation":      true,
		"signAlgorithm":             "ES256",
		"authUrlAdditionalParams":   map[string]any{"acr_values": "AAL3_ANY"},
	})
	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags.Errors())
	require.Equal(t, "RS512", model.ClientAssertionSigningAlg.ValueString())
	require.True(t, model.StrictOIDCValidation.ValueBool())
	require.Equal(t, "ES256", model.SignAlgorithm.ValueString())
	require.True(t, model.AuthURLAdditionalParams.Equal(strmapattr.Value(map[string]string{"acr_values": "AAL3_ANY"})))

	model = &OAuthProviderModel{}
	model.SetValues(handler, map[string]any{"id": "google"})
	require.Equal(t, stringattr.Value(""), model.ClientAssertionSigningAlg)
	require.Equal(t, boolattr.Value(false), model.StrictOIDCValidation)
	require.Equal(t, stringattr.Value(""), model.SignAlgorithm)
	require.True(t, model.AuthURLAdditionalParams.Equal(strmapattr.Empty()))
}
