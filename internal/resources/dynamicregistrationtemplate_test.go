package resources_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/resources"
	"github.com/stretchr/testify/require"
)

func TestDynamicRegistrationTemplateCheckDestroyed(t *testing.T) {
	loadFails := func(t *testing.T, code string) *infra.Client {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"errorCode":%q,"errorDescription":"Bad request"}`, code)
		}))
		t.Cleanup(server.Close)
		return infra.NewClient("test", "K2placeholder", server.URL)
	}
	checker, ok := resources.NewDynamicRegistrationTemplateResource().(resources.DestroyChecker)
	require.True(t, ok)

	t.Run("template not found", func(t *testing.T) {
		err := checker.CheckDestroyed(context.Background(), loadFails(t, "E074835"), "P2aaaaaaaaaaaaaaaaaaaaaaaaaa", "", "DT2aaaaaaaaaaaaaaaaaaaaaaaaa")
		require.NoError(t, err)
	})

	t.Run("other bad request", func(t *testing.T) {
		err := checker.CheckDestroyed(context.Background(), loadFails(t, "E011003"), "P2aaaaaaaaaaaaaaaaaaaaaaaaaa", "", "DT2aaaaaaaaaaaaaaaaaaaaaaaaa")
		require.ErrorContains(t, err, "E011003")
	})
}
