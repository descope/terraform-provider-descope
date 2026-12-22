package gateway

import (
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var GatewayConfigSchema = schema.Schema{
	MarkdownDescription: "Reads the configuration file for deploying an agent gateway, with all of its current routes. Add the gateway's `descope_gateway_route` resources to `depends_on` so the file is read after they are applied.",
	Attributes:          GatewayConfigAttributes,
}

var GatewayConfigAttributes = map[string]schema.Attribute{
	"project_id": stringattr.Required(),
	"gateway_id": stringattr.Required(),
	"yaml":       stringattr.Generated(),
}

type GatewayConfigModel struct {
	ProjectID stringattr.Type `tfsdk:"project_id"`
	GatewayID stringattr.Type `tfsdk:"gateway_id"`
	YAML      stringattr.Type `tfsdk:"yaml"`
}

func (m *GatewayConfigModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.GatewayID, data, "gatewayId")
	return data
}

func (m *GatewayConfigModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.YAML, data, "yaml")
}

func (m *GatewayConfigModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}
