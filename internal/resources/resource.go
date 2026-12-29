package resources

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/descope/go-sdk/descope"
	"github.com/descope/terraform-provider-descope/internal/infra"
	res "github.com/descope/terraform-provider-descope/internal/models/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// The backend answers a missing resource with a 400 carrying this code instead of a 404, and a stale version on update the same way.
const resourceNotFoundCode = "E074805"

func NewAPIResourceResource() resource.Resource {
	return newResource[res.APIResourceModel]("api_resource", res.APIResourceSchema, resourceOps(res.APIResourceType))
}

func NewMCPResourceResource() resource.Resource {
	return newResource[res.MCPResourceModel]("mcp_resource", res.MCPResourceSchema, resourceOps(res.MCPResourceType))
}

func resourceOps(kind string) operations {
	const path = "/v1/mgmt/resource"

	read := func(ctx context.Context, c *infra.Client, projectID, id string) (map[string]any, error) {
		body, err := c.Get(ctx, projectID, path+"/load", map[string]string{"id": id})
		if err != nil {
			return nil, resourceError(err)
		}
		entity, err := unwrapEntity(body, "resource")
		if err != nil {
			return nil, err
		}
		if err := checkEntityType(entity, "type", kind, "resource", id); err != nil {
			return nil, err
		}
		return entity, checkResourceManageable(entity, kind, id)
	}

	update := func(ctx context.Context, c *infra.Client, projectID, id string, data map[string]any) (map[string]any, error) {
		current, err := read(ctx, c, projectID, id)
		if err != nil {
			return nil, err
		}
		entity := maps.Clone(data)
		entity["id"] = id
		entity["version"] = current["version"]
		entity["uri"] = "" // a stored value in this deprecated field always comes first in uris, and it can only be kept or emptied
		body, err := c.PostData(ctx, projectID, path+"/update", map[string]any{"resource": entity})
		if err != nil {
			return nil, resourceUpdateError(err, id)
		}
		return unwrapEntity(body, "resource")
	}

	return operations{
		Create: func(ctx context.Context, c *infra.Client, projectID string, data map[string]any) (string, map[string]any, error) {
			body, err := c.PostData(ctx, projectID, path+"/create", data)
			if err != nil {
				return "", nil, err
			}
			entity, err := unwrapEntity(body, "resource")
			if err != nil {
				return "", nil, err
			}
			id, _ := entity["id"].(string)
			return id, entity, nil
		},
		Read:   read,
		Update: update,
		Delete: func(ctx context.Context, c *infra.Client, projectID, id string) error {
			return resourceError(c.Post(ctx, projectID, path+"/delete", map[string]any{"id": id}))
		},
	}
}

func checkResourceManageable(entity map[string]any, kind, id string) error {
	settings, _ := entity["dynamicRegistrationSettings"].(map[string]any)
	if kind == "api" && settings != nil {
		return fmt.Errorf("the resource with id %s cannot be managed because it is an api resource with mcp server settings, which only mcp resources support", id)
	}
	if tags, _ := settings["tags"].([]any); slices.Contains(tags, any("gateway")) {
		return fmt.Errorf("the resource with id %s cannot be managed because it belongs to an agent gateway, which keeps it in sync with its routes", id)
	}
	for _, field := range []struct{ key, subject string }{{"userAccess", "user"}, {"clientAccess", "client"}} {
		if access, _ := entity[field.key].(string); access != "" && access != "allow" {
			return fmt.Errorf("the resource with id %s cannot be managed because its %s access is %q, and only resources that allow all users and clients are supported. Set it to allow in the Descope console or with the management API first", id, field.subject, access)
		}
	}
	return nil
}

func resourceUpdateError(err error, id string) error {
	if isResourceNotFound(err) {
		return fmt.Errorf("the resource with id %s was changed by another client during the update, run the apply again: %s", id, err.Error())
	}
	return err
}

func isResourceNotFound(err error) bool {
	de := descope.AsError(err)
	return de != nil && de.Code == resourceNotFoundCode
}

func resourceError(err error) error {
	if isResourceNotFound(err) {
		return fmt.Errorf("%w: %s", infra.ErrNotFound, err.Error())
	}
	return err
}
