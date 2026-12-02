package resources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/dynamicregistrationtemplate"
	"github.com/stretchr/testify/require"
)

func TestDynamicRegistrationTemplateMissingIsNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorCode":"E074835","errorDescription":"Dynamic registration template not found","errorMessage":"Dynamic registration template not found"}`))
	}))
	defer server.Close()

	r, ok := NewDynamicRegistrationTemplateResource().(*baseResource[dynamicregistrationtemplate.DynamicRegistrationTemplateModel, *dynamicregistrationtemplate.DynamicRegistrationTemplateModel])
	require.True(t, ok)
	client := infra.NewClient("test", "K123", server.URL)

	_, err := r.ops.Read(context.Background(), client, "P123", "T1")
	require.ErrorIs(t, err, infra.ErrNotFound)
	require.NoError(t, r.CheckDestroyed(context.Background(), client, "P123", "", "T1"))
}

func TestDynamicRegistrationTemplateOtherBadRequestIsNotNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorCode":"E011002","errorDescription":"Request is invalid","errorMessage":"invalid id"}`))
	}))
	defer server.Close()

	r, ok := NewDynamicRegistrationTemplateResource().(*baseResource[dynamicregistrationtemplate.DynamicRegistrationTemplateModel, *dynamicregistrationtemplate.DynamicRegistrationTemplateModel])
	require.True(t, ok)
	client := infra.NewClient("test", "K123", server.URL)

	_, err := r.ops.Read(context.Background(), client, "P123", "T1")
	require.ErrorContains(t, err, "E011002")
	require.False(t, infra.AsNotFoundError(err))
}
