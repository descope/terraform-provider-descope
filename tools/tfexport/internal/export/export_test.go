package export

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/discover"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/emit"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/read"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/warn"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestAdoptionWarningsFlagInboundApps(t *testing.T) {
	address, err := emit.ParseProjectAddress("descope_project.main")
	require.NoError(t, err)
	plan := &emit.Plan{
		ProjectAddress: address,
		Resources: []emit.Resource{
			{Type: "descope_inbound_app", Label: "partner", EntityID: "TPA123"},
			{Type: "descope_role", Label: "admin", EntityID: "ROL456"},
			{Type: "descope_inbound_app", Label: "mobile", EntityID: "TPA789"},
		},
	}

	warnings := adoptionWarnings(plan)

	require.Len(t, warnings, 2)
	require.Contains(t, warnings[0].Text, "descope_inbound_app.partner")
	require.Contains(t, warnings[0].Text, "already")
	require.Contains(t, warnings[1].Text, "descope_inbound_app.mobile")
	require.False(t, warnings[0].Lossy)
}

func TestAdoptionWarningsOnlyWhenAdopting(t *testing.T) {
	plan := &emit.Plan{Resources: []emit.Resource{{Type: "descope_inbound_app", Label: "partner", EntityID: "TPA123"}}}

	require.Empty(t, adoptionWarnings(plan))
}

func TestGatewayClientsAreNeverExported(t *testing.T) {
	testCases := []struct {
		name      string
		gateways  string
		resources []string
		lossy     bool
	}{
		{"gateways listed", `{"gateways":[{"id":"AGW1","name":"tools","clientId":"C2"}]}`, []string{"descope_gateway", "descope_gateway_route", "descope_inbound_app"}, false},
		{"no gateways", `{"gateways":[]}`, []string{"descope_inbound_app", "descope_inbound_app"}, false},
		{"gateways failed", "", nil, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/v1/mgmt/gateway/all", func(w http.ResponseWriter, _ *http.Request) {
				if tc.gateways == "" {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				_, _ = w.Write([]byte(tc.gateways))
			})
			mux.HandleFunc("/v1/mgmt/gateway/route/all", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"routes":[{"id":"AGR1","name":"search"}]}`))
			})
			mux.HandleFunc("/v1/mgmt/thirdparty/apps/load", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"apps":[{"id":"TPA1","name":"partner","clientId":"C1"},{"id":"TPA2","name":"Agent Gateway: tools","clientId":"C2"}]}`))
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			instances, warnings := discoverGatewaysAndInboundApps(context.Background(), infra.NewClient("test", "key", server.URL), "P1")

			var resources []string
			for _, instance := range instances {
				resources = append(resources, instance.Resource)
			}
			require.Equal(t, tc.resources, resources)
			require.Equal(t, tc.lossy, warn.Incomplete(warnings))
			if tc.lossy {
				require.Contains(t, warnings[0].Text, "inbound apps")
			}
		})
	}
}

func TestIsUnsetPolicyRuleSettings(t *testing.T) {
	result := func(resource, defaultAction string) read.Result {
		object := types.ObjectValueMust(map[string]attr.Type{"default_action": types.StringType}, map[string]attr.Value{"default_action": types.StringValue(defaultAction)})
		return read.Result{Instance: discover.Instance{Resource: resource}, Object: object}
	}
	require.True(t, isUnsetPolicyRuleSettings(result("descope_policy_rule_settings", "")))
	require.False(t, isUnsetPolicyRuleSettings(result("descope_policy_rule_settings", "block")))
	require.False(t, isUnsetPolicyRuleSettings(result("descope_auth_access_policy", "")))
}

func TestPolicyRuleWarnings(t *testing.T) {
	plan := &emit.Plan{Resources: []emit.Resource{{Type: "descope_role", Label: "admin"}}}
	require.Empty(t, policyRuleWarnings(plan))

	plan.Resources = append(plan.Resources, emit.Resource{Type: "descope_policy_rule_settings", Label: "main"})
	warnings := policyRuleWarnings(plan)
	require.Len(t, warnings, 1)
	require.Contains(t, warnings[0].Text, "descope_policy_rule_settings.main")
	require.False(t, warnings[0].Lossy)
}
