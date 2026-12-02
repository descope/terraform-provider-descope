package resources

import (
	"context"
	"fmt"
	"maps"

	"github.com/descope/go-sdk/descope"
	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/dynamicregistrationtemplate"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// The load endpoint reports a missing template as a bad request with this code rather than a 404.
const dynamicRegistrationTemplateNotFound = "E074835"

// Dynamic registration templates nest the entity under a "template" key in responses and in update requests, but not in create requests.
// Updates must send the stored version, so Update loads the template first.
func NewDynamicRegistrationTemplateResource() resource.Resource {
	return newResource[dynamicregistrationtemplate.DynamicRegistrationTemplateModel]("dynamic_registration_template", dynamicregistrationtemplate.Schema, operations{
		Create: func(ctx context.Context, c *infra.Client, projectID string, data map[string]any) (string, map[string]any, error) {
			body, err := c.PostData(ctx, projectID, "/v1/mgmt/resource/dynamic-registration-template/create", data)
			if err != nil {
				return "", nil, err
			}
			entity, err := unwrapEntity(body, "template")
			if err != nil {
				return "", nil, err
			}
			id, _ := entity["id"].(string)
			return id, entity, nil
		},
		Read: func(ctx context.Context, c *infra.Client, projectID, id string) (map[string]any, error) {
			body, err := c.Get(ctx, projectID, "/v1/mgmt/resource/dynamic-registration-template/load", map[string]string{"id": id})
			if descope.AsError(err, dynamicRegistrationTemplateNotFound) != nil {
				return nil, fmt.Errorf("%w: %w", infra.ErrNotFound, err)
			}
			if err != nil {
				return nil, err
			}
			return unwrapEntity(body, "template")
		},
		Update: func(ctx context.Context, c *infra.Client, projectID, id string, data map[string]any) (map[string]any, error) {
			loaded, err := c.Get(ctx, projectID, "/v1/mgmt/resource/dynamic-registration-template/load", map[string]string{"id": id})
			if err != nil {
				return nil, err
			}
			current, err := unwrapEntity(loaded, "template")
			if err != nil {
				return nil, err
			}
			template := maps.Clone(data)
			template["id"] = id
			template["version"] = current["version"]
			body, err := c.PostData(ctx, projectID, "/v1/mgmt/resource/dynamic-registration-template/update", map[string]any{"template": template})
			if err != nil {
				return nil, err
			}
			return unwrapEntity(body, "template")
		},
		Delete: func(ctx context.Context, c *infra.Client, projectID, id string) error {
			return c.Post(ctx, projectID, "/v1/mgmt/resource/dynamic-registration-template/delete", map[string]any{"id": id})
		},
	})
}
