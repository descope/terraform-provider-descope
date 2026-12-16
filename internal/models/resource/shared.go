package resource

import (
	"strings"

	"github.com/descope/terraform-provider-descope/internal/attrs/listattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/objattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strlistattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
)

func sharedResourceValues(h *helpers.Handler, name, description stringattr.Type, uris strlistattr.Type) map[string]any {
	data := map[string]any{}
	stringattr.Get(name, data, "name")
	stringattr.Get(description, data, "description")
	strlistattr.Get(uris, data, "uris", h)
	return data
}

func setSharedResourceValues(h *helpers.Handler, data map[string]any, name, description *stringattr.Type, uris *strlistattr.Type) {
	stringattr.Set(name, data, "name")
	stringattr.Set(description, data, "description")
	strlistattr.Set(uris, data, "uris", h)
}

func resourceScopesValues(h *helpers.Handler, data map[string]any, permissions, connections listattr.Type[ResourceScopeModel]) {
	scopes := map[string]any{}
	listattr.Get(permissions, scopes, "permissionsScopes", h)
	listattr.Get(connections, scopes, "connectionsScopes", h)
	data["scopes"] = scopes
}

func setResourceScopesValues(h *helpers.Handler, data map[string]any, permissions, connections *listattr.Type[ResourceScopeModel]) {
	scopes, _ := data["scopes"].(map[string]any)
	listattr.Set(permissions, scopes, "permissionsScopes", h)
	listattr.Set(connections, scopes, "connectionsScopes", h)
}

func resourceTranslationValues(h *helpers.Handler, data map[string]any, translation objattr.Type[ResourceTranslationModel]) {
	if translation.IsUnknown() {
		return
	}
	if translation.IsNull() {
		data["translate"] = false
		data["translateConnectorID"] = ""
		data["translateSourceLang"] = ""
		data["translateTargetLangs"] = []string{}
		return
	}
	objattr.Get(translation, data, helpers.RootKey, h)
}

func setResourceTranslationValues(h *helpers.Handler, data map[string]any, translation *objattr.Type[ResourceTranslationModel]) {
	if enabled, _ := data["translate"].(bool); !enabled {
		*translation = objattr.Value[ResourceTranslationModel](nil)
		return
	}
	objattr.Set(translation, data, helpers.RootKey, h, objattr.AlwaysSetAttributeValue)
}

func resourceRARValues(h *helpers.Handler, data map[string]any, schemas listattr.Type[ResourceRARSchemaModel]) {
	settings := map[string]any{}
	listattr.Get(schemas, settings, "schemas", h)
	data["rarSettings"] = settings
}

func setResourceRARValues(h *helpers.Handler, data map[string]any, schemas *listattr.Type[ResourceRARSchemaModel]) {
	settings, _ := data["rarSettings"].(map[string]any)
	listattr.Set(schemas, settings, "schemas", h)
}

func enabledObjectValues[T any, M helpers.Model[T]](h *helpers.Handler, data map[string]any, key string, o objattr.Type[T], disabled map[string]any) {
	if o.IsUnknown() {
		return
	}
	if o.IsNull() {
		data[key] = disabled
		return
	}
	objattr.Get[T, M](o, data, key, h)
}

func setEnabledObjectValues[T any, M helpers.Model[T]](h *helpers.Handler, data map[string]any, key string, o *objattr.Type[T]) {
	settings, _ := data[key].(map[string]any)
	if enabled, _ := settings["enabled"].(bool); !enabled {
		*o = objattr.Value[T](nil)
		return
	}
	objattr.Set[T, M](o, data, key, h, objattr.AlwaysSetAttributeValue)
}

func validateResourceURIs(h *helpers.Handler, uris strlistattr.Type) {
	if helpers.HasUnknownValues(uris) {
		return
	}
	seen := map[string]string{}
	for uri := range strlistattr.Iterator(uris, h) {
		if uri != strings.TrimSpace(uri) {
			h.Invalid("The uris attribute value %q must not have leading or trailing whitespace", uri)
			return
		}
		normalized := normalizeResourceURI(uri)
		if other, ok := seen[normalized]; ok {
			h.Conflict("The uris attribute values %q and %q are the same audience, as the scheme and host are case insensitive and a trailing slash is ignored", other, uri)
			return
		}
		seen[normalized] = uri
	}
}

func normalizeResourceURI(uri string) string {
	uri = strings.TrimSuffix(strings.TrimSpace(uri), "/")
	i := strings.Index(uri, "://")
	if i < 0 {
		return uri
	}
	j := strings.IndexAny(uri[i+3:], "/?#")
	if j < 0 {
		return strings.ToLower(uri)
	}
	return strings.ToLower(uri[:i+3+j]) + uri[i+3+j:]
}
