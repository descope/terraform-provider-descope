package resources

import (
	"context"
	"maps"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/dynamicregistrationtemplate"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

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
