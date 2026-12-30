package resources

import (
	"context"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/sessionclassification"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func NewSessionClassificationResource() resource.Resource {
	const path = "/v1/mgmt/sessionclassification"
	return newResource[sessionclassification.SessionClassificationModel]("session_classification", sessionclassification.Schema, operations{
		CreateOverwrites: true,
		Create: func(ctx context.Context, c *infra.Client, projectID string, data map[string]any) (string, map[string]any, error) {
			id, _ := data["name"].(string)
			entity, err := c.PostData(ctx, projectID, path, data)
			return id, entity, err
		},
		Read: func(ctx context.Context, c *infra.Client, projectID, id string) (map[string]any, error) {
			return c.Get(ctx, projectID, path, map[string]string{"name": id})
		},
		Update: func(ctx context.Context, c *infra.Client, projectID, _ string, data map[string]any) (map[string]any, error) {
			return c.PostData(ctx, projectID, path, data)
		},
		Delete: func(ctx context.Context, c *infra.Client, projectID, id string) error {
			return c.Del(ctx, projectID, path, map[string]string{"name": id})
		},
	})
}
