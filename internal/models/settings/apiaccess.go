package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
)

const disabledDeprecationMessage = "The disabled attribute has been replaced by enable_api_access, which has the opposite meaning: replace disabled = true with enable_api_access = false, and disabled = false with enable_api_access = true."

func setAPIAccess(enableAPIAccess, disabled *boolattr.Type, data map[string]any) {
	boolattr.Set(enableAPIAccess, data, "enabled")
	boolattr.SetNot(disabled, data, "enabled")
}

func validateAPIAccess(h *helpers.Handler, enableAPIAccess, disabled boolattr.Type) {
	if helpers.HasUnknownValues(enableAPIAccess, disabled) {
		return
	}
	if !enableAPIAccess.IsNull() && !disabled.IsNull() && enableAPIAccess.ValueBool() == disabled.ValueBool() {
		h.Conflict("The deprecated disabled attribute contradicts enable_api_access, which has the opposite meaning. Remove disabled from the configuration, and remove both attributes from ignore_changes if either one is listed there.")
	}
}

func planAPIAccess(h *helpers.Handler, enableAPIAccess, disabled *boolattr.Type, configEnableAPIAccess, configDisabled boolattr.Type, method string) {
	validateAPIAccess(h, configEnableAPIAccess, configDisabled)
	if configEnableAPIAccess.IsNull() && configDisabled.IsNull() {
		h.Warn("API Access Not Managed", "The enable_api_access attribute isn't set, so the current setting for using %s authentication directly via API and SDK calls is left as is. New projects start with it turned off, so set enable_api_access = true if you use %s outside of authentication flows, or false otherwise.", method, method)
	}
	if configEnableAPIAccess.IsNull() && !configDisabled.IsNull() {
		*enableAPIAccess = invertAPIAccess(configDisabled)
	}
	if configDisabled.IsNull() && !enableAPIAccess.IsNull() {
		*disabled = invertAPIAccess(*enableAPIAccess)
	}
}

func invertAPIAccess(value boolattr.Type) boolattr.Type {
	if value.IsUnknown() {
		return value
	}
	return boolattr.Value(!value.ValueBool())
}
