package resources

import (
	"context"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/scopeclaimmapping"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func NewScopeClaimMappingResource() resource.Resource {
	const path = "/v1/mgmt/scopeClaimMapping"
	read := func(ctx context.Context, c *infra.Client, projectID, _ string) (map[string]any, error) {
		return c.PostData(ctx, projectID, path+"/get", nil)
	}
	return newSingletonResource[scopeclaimmapping.ProjectScopeClaimMappingModel]("scope_claim_mapping", scopeclaimmapping.Schema, operations{
		Read: read,
		Update: func(ctx context.Context, c *infra.Client, projectID, id string, data map[string]any) (map[string]any, error) {
			if err := c.Post(ctx, projectID, path+"/set", data); err != nil {
				return nil, err
			}
			return read(ctx, c, projectID, id)
		},
		Delete: func(ctx context.Context, c *infra.Client, projectID, _ string) error {
			return c.Post(ctx, projectID, path+"/delete", nil)
		},
	})
}
