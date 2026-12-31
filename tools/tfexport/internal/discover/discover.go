package discover

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/warn"
)

func Snapshot(ctx context.Context, client *infra.Client, projectID string) (map[string]any, error) {
	data, err := client.PostData(ctx, projectID, "/v1/mgmt/project/snapshot/export", map[string]any{"format": "plain"})
	if err != nil {
		return nil, err
	}
	files, ok := data["files"].(map[string]any)
	if !ok {
		return nil, errors.New("unexpected snapshot response: no files object")
	}
	return files, nil
}

func InboundApps(ctx context.Context, client *infra.Client, projectID string, gatewayClientIDs []string) ([]Instance, error) {
	data, err := client.Get(ctx, projectID, "/v1/mgmt/thirdparty/apps/load", nil)
	if err != nil {
		return nil, err
	}
	return inboundAppInstances(anyObjectList(data["apps"]), gatewayClientIDs), nil
}

func inboundAppInstances(apps []map[string]any, gatewayClientIDs []string) []Instance {
	var instances []Instance
	for _, app := range apps {
		id, _ := app["id"].(string)
		name, _ := app["name"].(string)
		clientID, _ := app["clientId"].(string)
		if id != "" && !slices.Contains(gatewayClientIDs, clientID) {
			instances = append(instances, Instance{Resource: "descope_inbound_app", ID: id, Name: name})
		}
	}
	return instances
}

func Gateways(ctx context.Context, client *infra.Client, projectID string) (instances []Instance, clientIDs []string, err error) {
	data, err := client.Get(ctx, projectID, "/v1/mgmt/gateway/all", nil)
	if err != nil {
		return nil, nil, err
	}
	for _, gateway := range anyObjectList(data["gateways"]) {
		id, _ := gateway["id"].(string)
		name, _ := gateway["name"].(string)
		clientID, _ := gateway["clientId"].(string)
		if id != "" {
			instances = append(instances, Instance{Resource: "descope_gateway", ID: id, Name: name})
			clientIDs = append(clientIDs, clientID)
		}
	}
	return instances, clientIDs, nil
}

func GatewayRoutes(ctx context.Context, client *infra.Client, projectID, gatewayID string) ([]Instance, error) {
	data, err := client.Get(ctx, projectID, "/v1/mgmt/gateway/route/all", map[string]string{"gatewayId": gatewayID})
	if err != nil {
		return nil, err
	}
	var instances []Instance
	for _, route := range anyObjectList(data["routes"]) {
		id, _ := route["id"].(string)
		name, _ := route["name"].(string)
		if id != "" {
			instances = append(instances, Instance{Resource: "descope_gateway_route", ID: id, Name: name})
		}
	}
	return instances, nil
}

func AuthAccessRules(ctx context.Context, client *infra.Client, projectID string) ([]Instance, error) {
	data, err := client.Get(ctx, projectID, "/v1/mgmt/authaccess/rule/all", nil)
	if err != nil {
		return nil, err
	}
	var instances []Instance
	for _, rule := range anyObjectList(data["rules"]) {
		id, _ := rule["id"].(string)
		name, _ := rule["name"].(string)
		if id != "" {
			instances = append(instances, Instance{Resource: "descope_auth_access_rule", ID: id, Name: name})
		}
	}
	return instances, nil
}

func PolicyRules(ctx context.Context, client *infra.Client, projectID string) ([]Instance, error) {
	const batchSize = 500
	var instances []Instance
	for page := 0; ; page++ {
		data, err := client.PostData(ctx, projectID, "/v1/mgmt/policies/rule/search", map[string]any{"page": page, "batchSize": batchSize})
		if err != nil {
			return nil, err
		}
		rules := anyObjectList(data["policyRules"])
		for _, rule := range rules {
			id, _ := rule["id"].(string)
			name, _ := rule["name"].(string)
			if id != "" {
				instances = append(instances, Instance{Resource: "descope_policy_rule", ID: id, Name: name})
			}
		}
		if len(rules) < batchSize {
			return instances, nil
		}
	}
}

func Resources(ctx context.Context, client *infra.Client, projectID string) ([]Instance, []warn.Warning, error) {
	data, err := client.Get(ctx, projectID, "/v1/mgmt/resources/load", nil)
	if err != nil {
		return nil, nil, err
	}
	instances, warnings := resourceInstances(anyObjectList(data["resources"]))
	return instances, warnings, nil
}

func resourceInstances(entities []map[string]any) (instances []Instance, warnings []warn.Warning) {
	kinds := map[any]string{"api": "descope_api_resource", "mcp": "descope_mcp_resource"}
	for _, entity := range entities {
		id, _ := entity["id"].(string)
		name, _ := entity["name"].(string)
		resource := kinds[entity["type"]]
		if id == "" || resource == "" || isGatewayResource(entity) {
			continue
		}
		if subject, access := restrictedResourceAccess(entity); subject != "" {
			warnings = append(warnings, warn.Lost("Skipped %s %s %q: its %s access is %q, and only resources that allow all users and clients are supported", resource, id, name, subject, access))
			continue
		}
		if settings, _ := entity["dynamicRegistrationSettings"].(map[string]any); entity["type"] == "api" && settings != nil {
			warnings = append(warnings, warn.Lost("Skipped %s %s %q: it has mcp server settings, which only mcp resources support", resource, id, name))
			continue
		}
		instances = append(instances, Instance{Resource: resource, ID: id, Name: name})
	}
	return instances, warnings
}

func restrictedResourceAccess(entity map[string]any) (subject, access string) {
	for _, field := range []struct{ key, subject string }{{"userAccess", "user"}, {"clientAccess", "client"}} {
		if value, _ := entity[field.key].(string); value != "" && value != "allow" {
			return field.subject, value
		}
	}
	return "", ""
}

func isGatewayResource(entity map[string]any) bool {
	settings, _ := entity["dynamicRegistrationSettings"].(map[string]any)
	tags, _ := settings["tags"].([]any)
	return slices.Contains(tags, any("gateway"))
}

func ResolveAuthorizationIDs(ctx context.Context, client *infra.Client, projectID string, instances []Instance) (resolved []Instance, warnings []warn.Warning) {
	live := map[string]map[string]string{}
	for resource, load := range map[string]func() (map[string]string, error){
		"descope_role":       func() (map[string]string, error) { return loadRoles(ctx, client, projectID) },
		"descope_permission": func() (map[string]string, error) { return loadPermissions(ctx, client, projectID) },
	} {
		if !slices.ContainsFunc(instances, func(i Instance) bool { return i.Resource == resource }) {
			continue
		}
		ids, err := load()
		if err != nil {
			warnings = append(warnings, warn.Lost("Failed to resolve %s ids: %s", resource, err.Error()))
			continue
		}
		live[resource] = ids
	}

	for _, instance := range instances {
		if ids, ok := live[instance.Resource]; ok {
			id, ok := ids[instance.Name]
			if !ok {
				warnings = append(warnings, warn.Lost("Skipped %s %q: no entity with that name exists", instance.Resource, instance.Name))
				continue
			}
			instance.ID = id
		}
		resolved = append(resolved, instance)
	}
	return resolved, warnings
}

func loadRoles(ctx context.Context, client *infra.Client, projectID string) (map[string]string, error) {
	data, err := client.PostData(ctx, projectID, "/v1/mgmt/role/search", map[string]any{})
	if err != nil {
		return nil, err
	}
	return idsByName(data["roles"]), nil
}

func loadPermissions(ctx context.Context, client *infra.Client, projectID string) (map[string]string, error) {
	data, err := client.Get(ctx, projectID, "/v1/mgmt/permission/all", nil)
	if err != nil {
		return nil, err
	}
	return idsByName(data["permissions"]), nil
}

func idsByName(value any) map[string]string {
	ids := map[string]string{}
	for _, entry := range anyObjectList(value) {
		id, _ := entry["id"].(string)
		name, _ := entry["name"].(string)
		if id != "" && name != "" {
			ids[name] = id
		}
	}
	return ids
}

func DumpIndex(w io.Writer, files map[string]any) {
	for _, path := range sortedKeys(files) {
		_, _ = fmt.Fprintf(w, "%s\n", path)
		dumpValue(w, files[path], 1)
	}
}

func dumpValue(w io.Writer, value any, depth int) {
	indent := strings.Repeat("    ", depth)
	switch v := value.(type) {
	case map[string]any:
		if depth > 3 {
			_, _ = fmt.Fprintf(w, "%s{%d keys}\n", indent, len(v))
			return
		}
		for _, key := range sortedKeys(v) {
			_, _ = fmt.Fprintf(w, "%s%s: %s\n", indent, key, describe(v[key]))
			switch nested := v[key].(type) {
			case map[string]any:
				dumpValue(w, nested, depth+1)
			case []any:
				if len(nested) > 0 {
					dumpValue(w, nested[0], depth+1)
				}
			}
		}
	case []any:
		if len(v) > 0 {
			_, _ = fmt.Fprintf(w, "%sfirst of %d: %s\n", indent, len(v), describe(v[0]))
			if nested, ok := v[0].(map[string]any); ok {
				dumpValue(w, nested, depth+1)
			}
		}
	default:
		_, _ = fmt.Fprintf(w, "%s%s\n", indent, describe(v))
	}
}

func describe(value any) string {
	switch v := value.(type) {
	case string:
		if len(v) > 48 {
			return fmt.Sprintf("string(%d)", len(v))
		}
		return fmt.Sprintf("%q", v)
	case map[string]any:
		return fmt.Sprintf("object{%s}", strings.Join(sortedKeys(v), ", "))
	case []any:
		return fmt.Sprintf("array(%d)", len(v))
	case nil:
		return "null"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
