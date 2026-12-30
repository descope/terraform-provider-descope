package resources

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/sessionclassification"
	"github.com/stretchr/testify/require"
)

func TestSessionClassificationOperations(t *testing.T) {
	var method, query string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/mgmt/sessionclassification" || r.Header.Get("Authorization") != "Bearer P1:key" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		method, query, body = r.Method, r.URL.RawQuery, nil
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"name":"support staff","maxConcurrentSessions":3,"createdTime":1700000000}`))
	}))
	defer server.Close()

	ctx := context.Background()
	client := infra.NewClient("test", "key", server.URL)
	base, ok := NewSessionClassificationResource().(*baseResource[sessionclassification.SessionClassificationModel, *sessionclassification.SessionClassificationModel])
	require.True(t, ok)
	ops := base.ops
	data := map[string]any{"name": "support staff", "maxConcurrentSessions": float64(3)}

	id, entity, err := ops.Create(ctx, client, "P1", data)
	require.NoError(t, err)
	require.Equal(t, "support staff", id)
	require.Equal(t, float64(1700000000), entity["createdTime"])
	require.Equal(t, http.MethodPost, method)
	require.Equal(t, data, body)

	entity, err = ops.Update(ctx, client, "P1", id, data)
	require.NoError(t, err)
	require.Equal(t, float64(3), entity["maxConcurrentSessions"])
	require.Equal(t, http.MethodPost, method)
	require.Equal(t, data, body)

	entity, err = ops.Read(ctx, client, "P1", id)
	require.NoError(t, err)
	require.Equal(t, "support staff", entity["name"])
	require.Equal(t, http.MethodGet, method)
	require.Equal(t, "name=support+staff", query)

	require.NoError(t, ops.Delete(ctx, client, "P1", id))
	require.Equal(t, http.MethodDelete, method)
	require.Equal(t, "name=support+staff", query)
}
