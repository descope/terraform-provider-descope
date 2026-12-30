package export

import (
	"context"
	"fmt"
	"strings"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/discover"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/emit"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/prune"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/read"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/registry"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/warn"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func ReadProject(ctx context.Context, client *infra.Client, projectID, only string) ([]read.Result, []warn.Warning, error) {
	loaded := registry.Load(ctx)

	files, err := discover.Snapshot(ctx, client, projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to export project snapshot: %w", err)
	}
	instances, warnings := discover.Instances(files, registry.ConnectorTypes(ctx, loaded))
	instances = append(instances, read.Singletons(loaded, projectID)...)
	if _, ok := loaded["descope_project"]; ok {
		instances = append(instances, discover.Instance{Resource: "descope_project", ID: projectID, Name: "imported_project"})
	}
	gatewaysAndApps, gatewayWarnings := discoverGatewaysAndInboundApps(ctx, client, projectID)
	instances = append(instances, gatewaysAndApps...)
	warnings = append(warnings, gatewayWarnings...)
	authAccessRules, err := discover.AuthAccessRules(ctx, client, projectID)
	if err != nil {
		warnings = append(warnings, warn.Lost("Failed to list auth access rules: %s", err.Error()))
	}
	instances = append(instances, authAccessRules...)
	resources, resourceWarnings, err := discover.Resources(ctx, client, projectID)
	if err != nil {
		warnings = append(warnings, warn.Lost("Failed to list resources: %s", err.Error()))
	}
	instances = append(instances, resources...)
	warnings = append(warnings, resourceWarnings...)
	instances, resolveWarnings := discover.ResolveAuthorizationIDs(ctx, client, projectID, instances)
	warnings = append(warnings, resolveWarnings...)

	if only != "" {
		var filtered []discover.Instance
		for _, instance := range instances {
			if strings.Contains(instance.Resource, only) {
				filtered = append(filtered, instance)
			}
		}
		instances = filtered
	}

	results, readWarnings := read.All(ctx, client, loaded, projectID, instances)
	return results, append(warnings, readWarnings...), nil
}

// Every gateway owns an inbound app that must not be exported as a separate resource, so inbound apps depend on the gateways.
func discoverGatewaysAndInboundApps(ctx context.Context, client *infra.Client, projectID string) (instances []discover.Instance, warnings []warn.Warning) {
	gateways, gatewayClientIDs, err := discover.Gateways(ctx, client, projectID)
	if err != nil {
		return nil, []warn.Warning{warn.Lost("Failed to list gateways, so inbound apps are left out too, since the ones that belong to gateways can't be told apart: %s", err.Error())}
	}
	instances = append(instances, gateways...)
	for _, gateway := range gateways {
		routes, err := discover.GatewayRoutes(ctx, client, projectID, gateway.ID)
		if err != nil {
			warnings = append(warnings, warn.Lost("Failed to list the routes of gateway %s: %s", gateway.ID, err.Error()))
		}
		instances = append(instances, routes...)
	}
	inboundApps, err := discover.InboundApps(ctx, client, projectID, gatewayClientIDs)
	if err != nil {
		warnings = append(warnings, warn.Lost("Failed to list inbound apps: %s", err.Error()))
	}
	instances = append(instances, inboundApps...)
	return instances, warnings
}

func projectNameOf(results []read.Result) string {
	for _, result := range results {
		if result.Instance.Resource != "descope_project" {
			continue
		}
		if value, ok := result.Object.Attributes()["name"].(basetypes.StringValue); ok {
			return value.ValueString()
		}
	}
	return ""
}

type Options struct {
	Only           string
	ProjectAddress string
	ImportPrefix   string
	NamePrefix     string
}

func Run(ctx context.Context, client *infra.Client, projectID, outDir string, options Options) (int, []warn.Warning, error) {
	plan := &emit.Plan{ProjectID: projectID, NamePrefix: options.NamePrefix}
	if options.ProjectAddress != "" {
		address, err := emit.ParseProjectAddress(options.ProjectAddress)
		if err != nil {
			return 0, nil, err
		}
		plan.ProjectAddress = address
	}
	if options.ImportPrefix != "" {
		prefix, err := emit.ParseModulePrefix(options.ImportPrefix)
		if err != nil {
			return 0, nil, err
		}
		plan.ImportPrefix = prefix
	}
	if options.NamePrefix != "" {
		if err := emit.ValidateNamePrefix(options.NamePrefix); err != nil {
			return 0, nil, err
		}
	}

	results, warnings, err := ReadProject(ctx, client, projectID, options.Only)
	if err != nil {
		return 0, warnings, err
	}

	loaded := registry.Load(ctx)
	labels := emit.NewLabels(options.NamePrefix)
	projectName := projectNameOf(results)
	redirectURL := builtinRedirectURL(results)
	for _, result := range results {
		if plan.ProjectAddress != nil && result.Instance.Resource == "descope_project" {
			continue
		}
		exportable := loaded[result.Instance.Resource]
		schema := exportable.ExportSchema()
		attrs, secrets := prune.Object(ctx, schema.Attributes, result.Object, true)
		if !prune.Meaningful(attrs) && exportable.ExportSingleton() {
			continue // nothing but defaults, so the resource is left out entirely
		}
		if isUnsetPolicyRuleSettings(result) {
			continue
		}
		if result.Instance.Builtin {
			attrs = withoutBuiltinRedirectURL(attrs, redirectURL)
			if uncustomized(attrs) {
				continue
			}
		}
		attrs, secrets = ensureValidConfig(ctx, exportable, result.Instance.Name, result.Object, attrs, secrets, func(format string, args ...any) {
			warnings = append(warnings, warn.Lost(format, args...))
		})

		_, hasProjectID := schema.Attributes["project_id"]
		_, hasMethod := schema.Attributes["method"]
		_, hasAppID := schema.Attributes["app_id"]
		label, fallback := result.Instance.Name, result.Instance.ID
		if exportable.ExportSingleton() || result.Instance.Resource == "descope_project" {
			label, fallback = projectName, "main"
		}

		resource := emit.Resource{
			Type:         result.Instance.Resource,
			EntityID:     result.Instance.ID,
			Label:        labels.Assign(result.Instance.Resource, label, fallback),
			Scope:        result.Instance.Scope,
			HasProjectID: hasProjectID,
			HasMethod:    hasMethod,
			HasAppID:     hasAppID,
			Attrs:        attrs,
		}
		// the ID formats match what baseResource.ImportState expects
		switch {
		case !hasProjectID:
			resource.ImportID = result.Instance.ID
		case exportable.ExportSingleton():
			resource.ImportID = projectID
		case (hasMethod || hasAppID) && result.Instance.Scope != "":
			resource.ImportID = projectID + "/" + result.Instance.Scope + "/" + result.Instance.ID
		default:
			resource.ImportID = projectID + "/" + result.Instance.ID
		}

		for _, secret := range secrets {
			switch {
			case secret.Required:
				warnings = append(warnings, warn.Note("Secret %s of %s.%s must be assigned via its generated variable", secret.Path, resource.Type, resource.Label))
			case secret.Dropped:
				warnings = append(warnings, warn.Note("Secret %s of %s.%s has a stored value that the generated configuration cannot carry: set it manually before applying, or the apply clears it", secret.Path, resource.Type, resource.Label))
			}
		}
		plan.Resources = append(plan.Resources, resource)
	}

	warnings = append(warnings, adoptionWarnings(plan)...)
	warnings = append(warnings, policyRuleWarnings(plan)...)

	if err := emit.Write(ctx, outDir, plan); err != nil {
		return 0, warnings, fmt.Errorf("failed to write output files: %w", err)
	}
	return len(plan.Resources), warnings, nil
}

func isUnsetPolicyRuleSettings(result read.Result) bool {
	if result.Instance.Resource != "descope_policy_rule_settings" {
		return false
	}
	value, ok := result.Object.Attributes()["default_action"].(basetypes.StringValue)
	return ok && value.ValueString() == ""
}

func adoptionWarnings(plan *emit.Plan) []warn.Warning {
	if plan.ProjectAddress == nil {
		return nil
	}
	var warnings []warn.Warning
	for _, resource := range plan.Resources {
		if resource.Type == "descope_inbound_app" {
			warnings = append(warnings, warn.Note("Inbound app %s.%s may already be managed by a descope_inbound_app resource in your configuration, which v0.3.x also supported: if it is, delete this generated resource and its import block, or both would manage the same app", resource.Type, resource.Label))
		}
	}
	return warnings
}

func policyRuleWarnings(plan *emit.Plan) []warn.Warning {
	var warnings []warn.Warning
	for _, resource := range plan.Resources {
		if resource.Type == "descope_policy_rule_settings" {
			warnings = append(warnings, warn.Note("Policy rules aren't exported, but %s.%s is: if the project has any, add them to the configuration before applying it to another project, or its default action decides the requests they would have matched", resource.Type, resource.Label))
		}
	}
	return warnings
}
