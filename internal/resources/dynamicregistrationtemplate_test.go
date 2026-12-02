package resources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/stretchr/testify/require"
)

func TestDynamicRegistrationTemplateNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorCode":"E074835","errorDescription":"Dynamic registration template not found","errorMessage":"Dynamic registration template not found"}`))
	}))
	defer server.Close()

	c := infra.NewClient("test", "K000000000000000000000000000", server.URL)
	r, ok := NewDynamicRegistrationTemplateResource().(DestroyChecker)
	require.True(t, ok)
	require.NoError(t, r.CheckDestroyed(context.Background(), c, "P0000000000000000000000000000", "", "DRT1"))
}

func TestDynamicRegistrationTemplateOtherBadRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorCode":"E011002","errorDescription":"Request is invalid","errorMessage":"Request is invalid"}`))
	}))
	defer server.Close()

	c := infra.NewClient("test", "K000000000000000000000000000", server.URL)
	r, ok := NewDynamicRegistrationTemplateResource().(DestroyChecker)
	require.True(t, ok)
	require.ErrorContains(t, r.CheckDestroyed(context.Background(), c, "P0000000000000000000000000000", "", "DRT1"), "E011002")
}
