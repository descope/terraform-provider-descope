package settings_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/models/settings"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

type apiAccessModel interface {
	Values(h *helpers.Handler) map[string]any
	SetValues(h *helpers.Handler, data map[string]any)
}

var apiAccessSchemas = map[string]struct {
	schema schema.Schema
	model  func() apiAccessModel
}{
	"otp":           {settings.OTPSettingsSchema, func() apiAccessModel { return &settings.OTPSettingsModel{} }},
	"magiclink":     {settings.MagicLinkSettingsSchema, func() apiAccessModel { return &settings.MagicLinkSettingsModel{} }},
	"enchantedlink": {settings.EnchantedLinkSettingsSchema, func() apiAccessModel { return &settings.EnchantedLinkSettingsModel{} }},
	"embeddedlink":  {settings.EmbeddedLinkSettingsSchema, func() apiAccessModel { return &settings.EmbeddedLinkSettingsModel{} }},
	"oauth":         {settings.OAuthSettingsSchema, func() apiAccessModel { return &settings.OAuthSettingsModel{} }},
	"passkey":       {settings.PasskeySettingsSchema, func() apiAccessModel { return &settings.PasskeySettingsModel{} }},
	"password":      {settings.PasswordSettingsSchema, func() apiAccessModel { return &settings.PasswordSettingsModel{} }},
	"sso":           {settings.SSOSettingsSchema, func() apiAccessModel { return &settings.SSOSettingsModel{} }},
	"totp":          {settings.TOTPSettingsSchema, func() apiAccessModel { return &settings.TOTPSettingsModel{} }},
	"notp":          {settings.NOTPSettingsSchema, func() apiAccessModel { return &settings.NOTPSettingsModel{} }},
	"push":          {settings.PushSettingsSchema, func() apiAccessModel { return &settings.PushSettingsModel{} }},
}

func apiAccessModels(t *testing.T, enable, disabled any) map[string]apiAccessModel {
	ctx := context.Background()
	models := map[string]apiAccessModel{}
	for method, entry := range apiAccessSchemas {
		objType, ok := entry.schema.Type().TerraformType(ctx).(tftypes.Object)
		require.True(t, ok)
		attrs := map[string]tftypes.Value{}
		for name, attrType := range objType.AttributeTypes {
			attrs[name] = tftypes.NewValue(attrType, nil)
		}
		attrs["enable_api_access"] = tftypes.NewValue(tftypes.Bool, enable)
		attrs["disabled"] = tftypes.NewValue(tftypes.Bool, disabled)
		state := tfsdk.State{Schema: entry.schema, Raw: tftypes.NewValue(objType, attrs)}
		model := entry.model()
		require.False(t, state.Get(ctx, model).HasError())
		models[method] = model
	}
	return models
}

func TestAPIAccessValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	tests := []struct {
		name     string
		enable   any
		disabled any
		enabled  any
	}{
		{"Enabled", true, nil, true},
		{"Disabled", false, nil, false},
		{"DisabledByOldAttribute", false, true, false},
		{"EnabledByOldAttribute", true, false, true},
		{"Unmanaged", tftypes.UnknownValue, nil, nil},
	}
	for _, test := range tests {
		for method, model := range apiAccessModels(t, test.enable, test.disabled) {
			t.Run(test.name+"/"+method, func(t *testing.T) {
				data := model.Values(h)
				enabled, ok := data["enabled"]
				if test.enabled == nil {
					require.False(t, ok)
				} else {
					require.Equal(t, test.enabled, enabled)
				}
			})
		}
	}
}

func TestAPIAccessSetValues(t *testing.T) {
	h := helpers.NewHandler(context.Background(), &diag.Diagnostics{})
	for _, prior := range []any{nil, tftypes.UnknownValue, true, false} {
		for _, enabled := range []bool{true, false} {
			for method, model := range apiAccessModels(t, prior, prior) {
				t.Run(fmt.Sprintf("%s/%v/%v", method, prior, enabled), func(t *testing.T) {
					model.SetValues(h, map[string]any{"enabled": enabled})
					fields := reflect.ValueOf(model).Elem()
					require.Equal(t, boolattr.Value(enabled), fields.FieldByName("EnableAPIAccess").Interface())
					require.Equal(t, boolattr.Value(!enabled), fields.FieldByName("Disabled").Interface())
				})
			}
		}
	}
}
