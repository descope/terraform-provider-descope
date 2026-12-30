package resources

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/stretchr/testify/require"
)

type policyRuleRequest struct {
	path string
	body map[string]any
}

func policyRuleServer(t *testing.T, responses map[string]string) (*infra.Client, *[]policyRuleRequest) {
	t.Helper()
	requests := &[]policyRuleRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body := map[string]any{}
		_ = json.Unmarshal(raw, &body)
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer P1:key" {
			t.Errorf("unexpected %s request with authorization %q", r.Method, r.Header.Get("Authorization"))
		}
		*requests = append(*requests, policyRuleRequest{r.URL.Path, body})
		response, ok := responses[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			response = `{"errorCode":"E000000","errorDescription":"rejected","errorMessage":"bad position"}`
		}
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	return infra.NewClient("test", "key", server.URL), requests
}

func TestPolicyRuleCreate(t *testing.T) {
	client, requests := policyRuleServer(t, map[string]string{
		"/v1/mgmt/policies/rule/create": `{"policyRule":{"id":"PR1","name":"a","evaluationOrder":3}}`,
	})
	for _, data := range []map[string]any{{"name": "a"}, {"name": "a", "evaluationOrder": int64(3)}} {
		*requests = nil
		id, rule, err := policyRuleOps().Create(context.Background(), client, "P1", data)
		require.NoError(t, err)
		require.Equal(t, "PR1", id)
		require.EqualValues(t, 3, rule["evaluationOrder"])
		require.Equal(t, []policyRuleRequest{{"/v1/mgmt/policies/rule/create", map[string]any{"policyRule": map[string]any{"name": "a"}}}}, *requests)
	}
}

func TestPolicyRuleCreateReorders(t *testing.T) {
	client, requests := policyRuleServer(t, map[string]string{
		"/v1/mgmt/policies/rule/create":  `{"policyRule":{"id":"PR1","evaluationOrder":3}}`,
		"/v1/mgmt/policies/rule/reorder": `{"policyRules":[]}`,
		"/v1/mgmt/policies/rule/load":    `{"policyRule":{"id":"PR1","evaluationOrder":1}}`,
	})
	_, rule, err := policyRuleOps().Create(context.Background(), client, "P1", map[string]any{"name": "a", "evaluationOrder": int64(1)})
	require.NoError(t, err)
	require.EqualValues(t, 1, rule["evaluationOrder"])
	require.Equal(t, []policyRuleRequest{
		{"/v1/mgmt/policies/rule/create", map[string]any{"policyRule": map[string]any{"name": "a"}}},
		{"/v1/mgmt/policies/rule/reorder", map[string]any{"ruleId": "PR1", "position": float64(1)}},
		{"/v1/mgmt/policies/rule/load", map[string]any{"id": "PR1"}},
	}, *requests)
}

func TestPolicyRuleCreateDeletesRuleWhenReorderFails(t *testing.T) {
	responses := map[string]string{
		"/v1/mgmt/policies/rule/create": `{"policyRule":{"id":"PR1","evaluationOrder":3}}`,
		"/v1/mgmt/policies/rule/delete": `{"id":"PR1"}`,
	}
	client, requests := policyRuleServer(t, responses)
	data := map[string]any{"name": "a", "evaluationOrder": int64(9)}
	_, _, err := policyRuleOps().Create(context.Background(), client, "P1", data)
	require.ErrorContains(t, err, "bad position")
	require.Equal(t, policyRuleRequest{"/v1/mgmt/policies/rule/delete", map[string]any{"id": "PR1"}}, (*requests)[2])

	delete(responses, "/v1/mgmt/policies/rule/delete")
	_, _, err = policyRuleOps().Create(context.Background(), client, "P1", data)
	require.ErrorContains(t, err, "the policy rule was created with id PR1 but could not be moved to its evaluation order")
	_, isValidation := infra.AsValidationError(err)
	require.False(t, isValidation)
}

func TestPolicyRuleCreateDeletesRuleWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	deleted := false
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/mgmt/policies/rule/create", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"policyRule":{"id":"PR1","evaluationOrder":3}}`))
	})
	mux.HandleFunc("/v1/mgmt/policies/rule/reorder", func(w http.ResponseWriter, _ *http.Request) {
		cancel()
		_, _ = w.Write([]byte(`{"policyRules":[]}`))
	})
	mux.HandleFunc("/v1/mgmt/policies/rule/delete", func(w http.ResponseWriter, _ *http.Request) {
		deleted = true
		_, _ = w.Write([]byte(`{"id":"PR1"}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	_, _, err := policyRuleOps().Create(ctx, infra.NewClient("test", "key", server.URL), "P1", map[string]any{"name": "a", "evaluationOrder": int64(1)})
	require.ErrorContains(t, err, "context canceled")
	require.True(t, deleted)
}

func TestPolicyRuleUpdate(t *testing.T) {
	client, requests := policyRuleServer(t, map[string]string{
		"/v1/mgmt/policies/rule/load":    `{"policyRule":{"id":"PR1","version":"9007199254740993","evaluationOrder":2}}`,
		"/v1/mgmt/policies/rule/update":  `{"policyRule":{"id":"PR1","version":"9007199254740994","evaluationOrder":1}}`,
		"/v1/mgmt/policies/rule/reorder": `{"policyRules":[]}`,
	})
	data := map[string]any{"name": "b", "evaluationOrder": int64(2)}
	rule, err := policyRuleOps().Update(context.Background(), client, "P1", "PR1", data)
	require.NoError(t, err)
	require.EqualValues(t, 2, rule["evaluationOrder"])
	require.Equal(t, map[string]any{"name": "b", "evaluationOrder": int64(2)}, data)
	require.Equal(t, []policyRuleRequest{
		{"/v1/mgmt/policies/rule/load", map[string]any{"id": "PR1"}},
		{"/v1/mgmt/policies/rule/update", map[string]any{"policyRule": map[string]any{"id": "PR1", "version": "9007199254740993", "name": "b"}}},
		{"/v1/mgmt/policies/rule/reorder", map[string]any{"ruleId": "PR1", "position": float64(2)}},
		{"/v1/mgmt/policies/rule/load", map[string]any{"id": "PR1"}},
	}, *requests)
}

func TestPolicyRuleReadAndDelete(t *testing.T) {
	client, requests := policyRuleServer(t, map[string]string{
		"/v1/mgmt/policies/rule/load":   `{"policyRule":null}`,
		"/v1/mgmt/policies/rule/delete": `{"id":"PR1"}`,
	})
	_, err := policyRuleOps().Read(context.Background(), client, "P1", "PR1")
	require.ErrorIs(t, err, infra.ErrNotFound)
	require.NoError(t, policyRuleOps().Delete(context.Background(), client, "P1", "PR1"))
	require.Equal(t, policyRuleRequest{"/v1/mgmt/policies/rule/delete", map[string]any{"id": "PR1"}}, (*requests)[1])
}

func TestPolicyRuleSettings(t *testing.T) {
	client, requests := policyRuleServer(t, map[string]string{
		"/v1/mgmt/policies/settings/load":   `{"settings":{"defaultAction":"","version":"0"}}`,
		"/v1/mgmt/policies/settings/update": `{"settings":{"defaultAction":"block","version":"1"}}`,
	})
	data, err := policyRuleSettingsOps().Read(context.Background(), client, "P1", "P1")
	require.NoError(t, err)
	require.Empty(t, data["defaultAction"])
	data, err = policyRuleSettingsOps().Update(context.Background(), client, "P1", "P1", map[string]any{"defaultAction": "block"})
	require.NoError(t, err)
	require.Equal(t, "block", data["defaultAction"])
	require.Equal(t, []policyRuleRequest{
		{"/v1/mgmt/policies/settings/load", map[string]any{}},
		{"/v1/mgmt/policies/settings/update", map[string]any{"settings": map[string]any{"defaultAction": "block"}}},
	}, *requests)
}
