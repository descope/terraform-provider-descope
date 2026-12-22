package datasources

import (
	"context"

	"github.com/descope/terraform-provider-descope/internal/infra"
	"github.com/descope/terraform-provider-descope/internal/models/gateway"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func NewGatewayConfigDataSource() datasource.DataSource {
	return newDataSource[gateway.GatewayConfigModel]("gateway_config", gateway.GatewayConfigSchema, func(ctx context.Context, c *infra.Client, projectID string, data map[string]any) (map[string]any, error) {
		id, _ := data["gatewayId"].(string)
		return c.Get(ctx, projectID, "/v1/mgmt/gateway/config", map[string]string{"id": id})
	})
}
