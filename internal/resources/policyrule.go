package resources

import (
	"context"
	"fmt"
	"maps"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/policyrule"
	"github.com/descope/terraform-provider-descope/internal/models/settings"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func NewPolicyRuleResource() resource.Resource {
	return newResource[policyrule.PolicyRuleModel]("policy_rule", policyrule.Schema, policyRuleOps())
}

func policyRuleOps() operations {
	const path = "/v1/mgmt/policies/rule"

	read := func(ctx context.Context, c *infra.Client, projectID, id string) (map[string]any, error) {
		body, err := c.PostData(ctx, projectID, path+"/load", map[string]any{"id": id})
		if err != nil {
			return nil, err
		}
		return unwrapEntity(body, "policyRule")
	}

	remove := func(ctx context.Context, c *infra.Client, projectID, id string) error {
		return c.Post(ctx, projectID, path+"/delete", map[string]any{"id": id})
	}

	reorder := func(ctx context.Context, c *infra.Client, projectID, id string, data, rule map[string]any) (map[string]any, error) {
		position, ok := data["evaluationOrder"].(int64)
		if !ok {
			return rule, nil
		}
		if current, _ := rule["evaluationOrder"].(float64); int64(current) == position {
			return rule, nil
		}
		if err := c.Post(ctx, projectID, path+"/reorder", map[string]any{"ruleId": id, "position": position}); err != nil {
			return nil, err
		}
		return read(ctx, c, projectID, id)
	}

	return operations{
		Create: func(ctx context.Context, c *infra.Client, projectID string, data map[string]any) (string, map[string]any, error) {
			entity := maps.Clone(data)
			delete(entity, "evaluationOrder")
			body, err := c.PostData(ctx, projectID, path+"/create", map[string]any{"policyRule": entity})
			if err != nil {
				return "", nil, err
			}
			rule, err := unwrapEntity(body, "policyRule")
			if err != nil {
				return "", nil, err
			}
			id, _ := rule["id"].(string)
			ordered, err := reorder(ctx, c, projectID, id, data, rule)
			if err != nil {
				if removeErr := remove(context.WithoutCancel(ctx), c, projectID, id); removeErr != nil {
					return "", nil, fmt.Errorf("the policy rule was created with id %s but could not be moved to its evaluation order: %s, or deleted: %s", id, err.Error(), removeErr.Error())
				}
				return "", nil, err
			}
			return id, ordered, nil
		},
		Read: read,
		Update: func(ctx context.Context, c *infra.Client, projectID, id string, data map[string]any) (map[string]any, error) {
			current, err := read(ctx, c, projectID, id)
			if err != nil {
				return nil, err
			}
			entity := maps.Clone(data)
			delete(entity, "evaluationOrder")
			entity["id"] = id
			entity["version"] = current["version"]
			body, err := c.PostData(ctx, projectID, path+"/update", map[string]any{"policyRule": entity})
			if err != nil {
				return nil, err
			}
			rule, err := unwrapEntity(body, "policyRule")
			if err != nil {
				return nil, err
			}
			return reorder(ctx, c, projectID, id, data, rule)
		},
		Delete: remove,
	}
}

func NewPolicyRuleSettingsResource() resource.Resource {
	return newSingletonResource[settings.PolicyRuleSettingsModel]("policy_rule_settings", settings.PolicyRuleSettingsSchema, policyRuleSettingsOps())
}

func policyRuleSettingsOps() operations {
	const path = "/v1/mgmt/policies/settings"

	return operations{
		Read: func(ctx context.Context, c *infra.Client, projectID, _ string) (map[string]any, error) {
			body, err := c.PostData(ctx, projectID, path+"/load", map[string]any{})
			if err != nil {
				return nil, err
			}
			return unwrapEntity(body, "settings")
		},
		Update: func(ctx context.Context, c *infra.Client, projectID, _ string, data map[string]any) (map[string]any, error) {
			body, err := c.PostData(ctx, projectID, path+"/update", map[string]any{"settings": data})
			if err != nil {
				return nil, err
			}
			return unwrapEntity(body, "settings")
		},
		Delete: noDelete,
	}
}
