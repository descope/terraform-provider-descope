package settings

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const disabledDeprecationMessage = "The disabled attribute has been replaced by enable_api_access, which has the opposite meaning: replace disabled = true with enable_api_access = false, and disabled = false with enable_api_access = true."

func validateAPIAccess(h *helpers.Handler, enableAPIAccess, disabled boolattr.Type) {
	if !enableAPIAccess.IsNull() && !disabled.IsNull() {
		h.Conflict("The deprecated disabled attribute cannot be set together with enable_api_access, remove it from the configuration")
	}
}

func planAPIAccess(h *helpers.Handler, plan *boolattr.Type, enableAPIAccess, disabled boolattr.Type, method string) {
	switch {
	case !enableAPIAccess.IsNull():
	case disabled.IsUnknown():
		*plan = types.BoolUnknown()
	case !disabled.IsNull():
		*plan = boolattr.Value(!disabled.ValueBool())
	default:
		h.Warn("API Access Not Managed", "The enable_api_access attribute isn't set, so the current setting for using %s authentication directly via API and SDK calls is left as is. New projects start with it turned off, so set enable_api_access = true if you use %s outside of authentication flows, or false otherwise.", method, method)
	}
}

func upgradeAPIAccessState(state map[string]any) {
	state["disabled"] = nil
}
