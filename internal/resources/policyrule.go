package resources

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/policyrule"
	"github.com/descope/terraform-provider-descope/internal/models/settings"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func NewPolicyRuleResource() resource.Resource {
	const path = "/v1/mgmt/policies/rule"

	read := func(ctx context.Context, c *infra.Client, projectID, id string) (map[string]any, error) {
		body, err := c.PostData(ctx, projectID, path+"/load", map[string]any{"id": id})
		if err != nil {
			return nil, err
		}
		return unwrapEntity(body, "policyRule")
	}

	return newResource[policyrule.PolicyRuleModel]("policy_rule", policyrule.Schema, operations{
		Create: func(ctx context.Context, c *infra.Client, projectID string, data map[string]any) (string, map[string]any, error) {
			body, err := c.PostData(ctx, projectID, path+"/create", map[string]any{"policyRule": data})
			if err != nil {
				return "", nil, err
			}
			entity, err := unwrapEntity(body, "policyRule")
			if err != nil {
				return "", nil, err
			}
			id, _ := entity["id"].(string)
			return id, entity, nil
		},
		Read: read,
		Update: func(ctx context.Context, c *infra.Client, projectID, id string, data map[string]any) (map[string]any, error) {
			current, err := read(ctx, c, projectID, id)
			if err != nil {
				return nil, err
			}
			entity := maps.Clone(data)
			entity["id"] = id
			entity["version"] = current["version"]
			body, err := c.PostData(ctx, projectID, path+"/update", map[string]any{"policyRule": entity})
			if err != nil {
				return nil, err
			}
			return unwrapEntity(body, "policyRule")
		},
		Delete: func(ctx context.Context, c *infra.Client, projectID, id string) error {
			return c.Post(ctx, projectID, path+"/delete", map[string]any{"id": id})
		},
	})
}

func NewPolicyRuleSettingsResource() resource.Resource {
	const path = "/v1/mgmt/policies/settings"

	addRuleOrder := func(ctx context.Context, c *infra.Client, projectID string, body map[string]any) (map[string]any, error) {
		entity, err := unwrapEntity(body, "settings")
		if err != nil {
			return nil, err
		}
		order, _, err := loadPolicyRuleOrder(ctx, c, projectID)
		if err != nil {
			return nil, err
		}
		ruleIDs := make([]any, len(order))
		for i, ruleID := range order {
			ruleIDs[i] = ruleID
		}
		return map[string]any{"defaultAction": entity["defaultAction"], "ruleIds": ruleIDs}, nil
	}

	read := func(ctx context.Context, c *infra.Client, projectID, _ string) (map[string]any, error) {
		body, err := c.PostData(ctx, projectID, path+"/load", map[string]any{})
		if err != nil {
			return nil, err
		}
		return addRuleOrder(ctx, c, projectID, body)
	}

	return newSingletonResource[settings.PolicyRuleSettingsModel]("policy_rule_settings", settings.PolicyRuleSettingsSchema, operations{
		Read: read,
		Update: func(ctx context.Context, c *infra.Client, projectID, id string, data map[string]any) (map[string]any, error) {
			planned, _ := data["ruleIds"].([]string)
			current, sharedPosition, err := loadPolicyRuleOrder(ctx, c, projectID)
			if err != nil {
				return nil, err
			}
			moves, err := planPolicyRuleMoves(current, planned)
			if err != nil {
				return nil, err
			}
			if len(moves) == 0 && sharedPosition {
				moves = append(moves, policyRuleMove{ruleID: planned[0], position: 1})
			}
			defaultAction, _ := data["defaultAction"].(string)
			var updated map[string]any
			if defaultAction != "" {
				updated, err = c.PostData(ctx, projectID, path+"/update", map[string]any{"settings": map[string]any{"defaultAction": defaultAction}})
				if err != nil {
					return nil, err
				}
			}
			for _, move := range moves {
				if err := c.Post(ctx, projectID, "/v1/mgmt/policies/rule/reorder", map[string]any{"ruleId": move.ruleID, "position": move.position}); err != nil {
					return nil, err
				}
			}
			if defaultAction != "" {
				return addRuleOrder(ctx, c, projectID, updated)
			}
			return read(ctx, c, projectID, id)
		},
		Delete: noDelete,
	})
}

func loadPolicyRuleOrder(ctx context.Context, c *infra.Client, projectID string) (ruleIDs []string, sharedPosition bool, err error) {
	const batchSize = 500
	ruleIDs = []string{}
	positions := map[float64]bool{}
	for page := 0; ; page++ {
		body, err := c.PostData(ctx, projectID, "/v1/mgmt/policies/rule/search", map[string]any{"page": page, "batchSize": batchSize})
		if err != nil {
			return nil, false, err
		}
		rules, _ := body["policyRules"].([]any)
		for _, rule := range rules {
			entity, _ := rule.(map[string]any)
			if id, _ := entity["id"].(string); id != "" {
				ruleIDs = append(ruleIDs, id)
			}
			if position, ok := entity["evaluationOrder"].(float64); ok {
				sharedPosition = sharedPosition || positions[position]
				positions[position] = true
			}
		}
		if len(rules) < batchSize {
			return ruleIDs, sharedPosition, nil
		}
	}
}

type policyRuleMove struct {
	ruleID   string
	position int
}

func planPolicyRuleMoves(current, planned []string) ([]policyRuleMove, error) {
	var unlisted, missing []string
	for _, id := range current {
		if !slices.Contains(planned, id) {
			unlisted = append(unlisted, id)
		}
	}
	for _, id := range planned {
		if !slices.Contains(current, id) {
			missing = append(missing, id)
		}
	}
	if len(unlisted) > 0 {
		return nil, fmt.Errorf("the rule_ids attribute must list every policy rule in the project, but these are missing from it: %s", strings.Join(unlisted, ", "))
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("the rule_ids attribute lists policy rules that do not exist in the project: %s", strings.Join(missing, ", "))
	}

	var moves []policyRuleMove
	order := slices.Clone(current)
	for i, id := range planned {
		if order[i] == id {
			continue
		}
		from := slices.Index(order, id)
		order = slices.Insert(slices.Delete(order, from, from+1), i, id)
		moves = append(moves, policyRuleMove{ruleID: id, position: i + 1})
	}
	return moves, nil
}
