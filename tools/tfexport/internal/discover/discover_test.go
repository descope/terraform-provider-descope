package discover_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/tools/tfexport/internal/discover"
	"github.com/stretchr/testify/require"
)

func TestDynamicRegistrationTemplates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/mgmt/resource/dynamic-registration-templates/load" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"templates":[{"id":"T1","name":"first"},{"id":"","name":"no id"},{"id":"T2","name":"second"}]}`))
	}))
	defer server.Close()

	client := infra.NewClient("test", "K123", server.URL)
	instances, err := discover.DynamicRegistrationTemplates(context.Background(), client, "P123")
	require.NoError(t, err)
	require.Equal(t, []discover.Instance{
		{Resource: "descope_dynamic_registration_template", ID: "T1", Name: "first"},
		{Resource: "descope_dynamic_registration_template", ID: "T2", Name: "second"},
	}, instances)
}
