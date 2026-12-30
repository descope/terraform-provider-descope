package resources

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/policyrule"
	"github.com/descope/terraform-provider-descope/internal/models/settings"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/stretchr/testify/require"
)

func TestPlanPolicyRuleMoves(t *testing.T) {
	apply := func(current []string, moves []policyRuleMove) []string {
		order := slices.Clone(current)
		for _, move := range moves {
			from := slices.Index(order, move.ruleID)
			order = slices.Insert(slices.Delete(order, from, from+1), move.position-1, move.ruleID)
		}
		return order
	}
	current := []string{"a", "b", "c", "d"}
	for _, planned := range [][]string{{"a", "b", "c", "d"}, {"d", "a", "b", "c"}, {"d", "c", "b", "a"}, {"b", "a", "d", "c"}} {
		moves, err := planPolicyRuleMoves(current, planned)
		require.NoError(t, err)
		require.Equal(t, planned, apply(current, moves))
	}

	moves, err := planPolicyRuleMoves(current, current)
	require.NoError(t, err)
	require.Empty(t, moves)

	_, err = planPolicyRuleMoves(current, []string{"a", "c"})
	require.ErrorContains(t, err, "these are missing from it: b, d")
	_, err = planPolicyRuleMoves([]string{"a"}, []string{"a", "x"})
	require.ErrorContains(t, err, "do not exist in the project: x")
}

func resourceOperations[T any, M helpers.ResourceModel[T]](t *testing.T, r resource.Resource) operations {
	t.Helper()
	base, ok := r.(*baseResource[T, M])
	require.True(t, ok)
	return base.ops
}

type policyRequest struct {
	path string
	body map[string]any
}

func policyServer(t *testing.T, respond func(path string, body map[string]any) any) (*infra.Client, *[]policyRequest) {
	t.Helper()
	requests := &[]policyRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{}
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer P1:key" || json.NewDecoder(r.Body).Decode(&body) != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		*requests = append(*requests, policyRequest{r.URL.Path, body})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(respond(r.URL.Path, body))
	}))
	t.Cleanup(server.Close)
	return infra.NewClient("test", "key", server.URL), requests
}

func TestPolicyRuleUpdateSendsCurrentVersion(t *testing.T) {
	client, requests := policyServer(t, func(_ string, _ map[string]any) any {
		return map[string]any{"policyRule": map[string]any{"id": "R1", "version": "7"}}
	})
	ops := resourceOperations[policyrule.PolicyRuleModel](t, NewPolicyRuleResource())

	_, err := ops.Update(t.Context(), client, "P1", "R1", map[string]any{"name": "rule"})
	require.NoError(t, err)
	require.Equal(t, []policyRequest{
		{"/v1/mgmt/policies/rule/load", map[string]any{"id": "R1"}},
		{"/v1/mgmt/policies/rule/update", map[string]any{"policyRule": map[string]any{"id": "R1", "version": "7", "name": "rule"}}},
	}, *requests)

	require.NoError(t, ops.Delete(t.Context(), client, "P1", "R1"))
	require.Equal(t, policyRequest{"/v1/mgmt/policies/rule/delete", map[string]any{"id": "R1"}}, (*requests)[2])
}

func TestPolicyRuleSettingsUpdate(t *testing.T) {
	order := []string{"a", "b", "c"}
	client, requests := policyServer(t, func(path string, body map[string]any) any {
		switch path {
		case "/v1/mgmt/policies/rule/search":
			rules := []any{}
			for _, id := range order {
				rules = append(rules, map[string]any{"id": id})
			}
			return map[string]any{"policyRules": rules}
		case "/v1/mgmt/policies/rule/reorder":
			id, _ := body["ruleId"].(string)
			position, _ := body["position"].(float64)
			from := slices.Index(order, id)
			order = slices.Insert(slices.Delete(order, from, from+1), int(position)-1, id)
		}
		return map[string]any{"settings": map[string]any{"defaultAction": "block"}}
	})
	ops := resourceOperations[settings.PolicyRuleSettingsModel](t, NewPolicyRuleSettingsResource())
	sent := func(path string) (bodies []map[string]any) {
		for _, request := range *requests {
			if request.path == path {
				bodies = append(bodies, request.body)
			}
		}
		return bodies
	}

	data, err := ops.Update(t.Context(), client, "P1", "P1", map[string]any{"ruleIds": []string{"c", "a", "b"}})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"defaultAction": "block", "ruleIds": []any{"c", "a", "b"}}, data)
	require.Equal(t, []map[string]any{{"ruleId": "c", "position": float64(1)}}, sent("/v1/mgmt/policies/rule/reorder"))
	require.Empty(t, sent("/v1/mgmt/policies/settings/update"))

	_, err = ops.Update(t.Context(), client, "P1", "P1", map[string]any{"defaultAction": "allow", "ruleIds": []string{"c", "a"}})
	require.ErrorContains(t, err, "these are missing from it: b")
	require.Empty(t, sent("/v1/mgmt/policies/settings/update"))

	_, err = ops.Update(t.Context(), client, "P1", "P1", map[string]any{"defaultAction": "allow", "ruleIds": []string{"c", "a", "b"}})
	require.NoError(t, err)
	require.Equal(t, []map[string]any{{"settings": map[string]any{"defaultAction": "allow"}}}, sent("/v1/mgmt/policies/settings/update"))
}

func TestPolicyRuleSettingsUpdateIgnoresStaleLoad(t *testing.T) {
	client, requests := policyServer(t, func(path string, body map[string]any) any {
		switch path {
		case "/v1/mgmt/policies/rule/search":
			return map[string]any{"policyRules": []any{map[string]any{"id": "a"}}}
		case "/v1/mgmt/policies/settings/update":
			return body
		}
		return map[string]any{"settings": map[string]any{"defaultAction": "block"}}
	})
	ops := resourceOperations[settings.PolicyRuleSettingsModel](t, NewPolicyRuleSettingsResource())

	data, err := ops.Update(t.Context(), client, "P1", "P1", map[string]any{"defaultAction": "allow", "ruleIds": []string{"a"}})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"defaultAction": "allow", "ruleIds": []any{"a"}}, data)
	for _, request := range *requests {
		require.NotEqual(t, "/v1/mgmt/policies/settings/load", request.path)
	}
}

func TestPolicyRuleSettingsUpdateSeparatesRulesSharingPosition(t *testing.T) {
	reorders := func(positions ...int) (moves []map[string]any) {
		client, requests := policyServer(t, func(path string, _ map[string]any) any {
			if path != "/v1/mgmt/policies/rule/search" {
				return map[string]any{"settings": map[string]any{"defaultAction": "block"}}
			}
			return map[string]any{"policyRules": []any{map[string]any{"id": "a", "evaluationOrder": positions[0]}, map[string]any{"id": "b", "evaluationOrder": positions[1]}}}
		})
		ops := resourceOperations[settings.PolicyRuleSettingsModel](t, NewPolicyRuleSettingsResource())
		_, err := ops.Update(t.Context(), client, "P1", "P1", map[string]any{"ruleIds": []string{"a", "b"}})
		require.NoError(t, err)
		for _, request := range *requests {
			if request.path == "/v1/mgmt/policies/rule/reorder" {
				moves = append(moves, request.body)
			}
		}
		return moves
	}
	require.Equal(t, []map[string]any{{"ruleId": "a", "position": float64(1)}}, reorders(1, 1))
	require.Empty(t, reorders(1, 2))
}

func TestLoadPolicyRuleOrderReadsEveryPage(t *testing.T) {
	client, requests := policyServer(t, func(_ string, body map[string]any) any {
		rules := []any{map[string]any{"id": "last"}}
		if body["page"] == float64(0) {
			rules = slices.Repeat([]any{map[string]any{"id": "a"}}, 500)
		}
		return map[string]any{"policyRules": rules}
	})
	ruleIDs, _, err := loadPolicyRuleOrder(t.Context(), client, "P1")
	require.NoError(t, err)
	require.Len(t, ruleIDs, 501)
	require.Equal(t, "last", ruleIDs[500])
	require.Len(t, *requests, 2)
}
