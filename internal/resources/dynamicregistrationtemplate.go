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

func NewDynamicRegistrationTemplateResource() resource.Resource {
	const path = "/v1/mgmt/resource/dynamic-registration-template"

	notFound := func(err error) error {
		if descope.AsError(err, "E074835") != nil {
			return fmt.Errorf("%w: %w", infra.ErrNotFound, err)
		}
		return err
	}

	read := func(ctx context.Context, c *infra.Client, projectID, id string) (map[string]any, error) {
		body, err := c.Get(ctx, projectID, path+"/load", map[string]string{"id": id})
		if err != nil {
			return nil, notFound(err)
		}
		return unwrapEntity(body, "template")
	}

	return newResource[dynamicregistrationtemplate.DynamicRegistrationTemplateModel]("dynamic_registration_template", dynamicregistrationtemplate.Schema, operations{
		Create: func(ctx context.Context, c *infra.Client, projectID string, data map[string]any) (string, map[string]any, error) {
			body, err := c.PostData(ctx, projectID, path+"/create", data)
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
		Read: read,
		Update: func(ctx context.Context, c *infra.Client, projectID, id string, data map[string]any) (map[string]any, error) {
			current, err := read(ctx, c, projectID, id)
			if err != nil {
				return nil, err
			}
			template := maps.Clone(data)
			template["id"] = id
			if version, ok := current["version"]; ok {
				template["version"] = version
			}
			body, err := c.PostData(ctx, projectID, path+"/update", map[string]any{"template": template})
			if err != nil {
				return nil, err
			}
			return unwrapEntity(body, "template")
		},
		Delete: func(ctx context.Context, c *infra.Client, projectID, id string) error {
			return notFound(c.Post(ctx, projectID, path+"/delete", map[string]any{"id": id}))
		},
	})
}
