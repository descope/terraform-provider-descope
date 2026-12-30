package gateway

import (
	"regexp"

	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/strsetattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

const (
	routeTypeResource = "resource"
	routeTypeCatalog  = "catalog"
	routeTypeCustom   = "custom"
)

var GatewayRouteSchema = schema.Schema{
	MarkdownDescription: "Manages a route in an agent gateway. Each route connects the gateway to one MCP server or API, and makes its tools available to agents that use the gateway. A route can connect to a resource in your project, to a server from the Descope catalog, or to any other MCP server.",
	Attributes:          GatewayRouteAttributes,
}

var slugValidator = stringvalidator.RegexMatches(regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`), "must only contain lowercase letters, digits, hyphens and periods, and start and end with a letter or a digit")

var GatewayRouteAttributes = map[string]schema.Attribute{
	"id":                  stringattr.Identifier(),
	"project_id":          stringattr.Required(stringplanmodifier.RequiresReplace()),
	"gateway_id":          stringattr.Required(stringplanmodifier.RequiresReplace()),
	"type":                stringattr.Required(stringvalidator.OneOf(routeTypeResource, routeTypeCatalog, routeTypeCustom), stringplanmodifier.RequiresReplace()),
	"slug":                stringattr.Required(slugValidator, stringvalidator.LengthAtMost(63), stringplanmodifier.RequiresReplace()),
	"resource_id":         stringattr.Default("", stringplanmodifier.RequiresReplace()),
	"catalog_id":          stringattr.Default("", stringplanmodifier.RequiresReplace()),
	"outbound_app_id":     stringattr.Default("", stringplanmodifier.RequiresReplace()),
	"outbound_app_scopes": strsetattr.Generated(),
	"server_url":          stringattr.Default("", stringattr.URLValidator, stringplanmodifier.RequiresReplace()),
	"name":                stringattr.Required(stringattr.StandardLenValidator),
	"open_api_schema_url": stringattr.Default("", stringattr.URLValidator),
}

type GatewayRouteModel struct {
	ID                stringattr.Type `tfsdk:"id"`
	ProjectID         stringattr.Type `tfsdk:"project_id"`
	GatewayID         stringattr.Type `tfsdk:"gateway_id"`
	Type              stringattr.Type `tfsdk:"type"`
	Slug              stringattr.Type `tfsdk:"slug"`
	ResourceID        stringattr.Type `tfsdk:"resource_id"`
	CatalogID         stringattr.Type `tfsdk:"catalog_id"`
	OutboundAppID     stringattr.Type `tfsdk:"outbound_app_id"`
	OutboundAppScopes strsetattr.Type `tfsdk:"outbound_app_scopes"`
	ServerURL         stringattr.Type `tfsdk:"server_url"`
	Name              stringattr.Type `tfsdk:"name"`
	OpenAPISchemaURL  stringattr.Type `tfsdk:"open_api_schema_url"`
}

func (m *GatewayRouteModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.GatewayID, data, "gatewayId")
	stringattr.Get(m.Type, data, "type")
	stringattr.Get(m.Slug, data, "slug")
	stringattr.Get(m.ResourceID, data, "resourceId")
	stringattr.Get(m.CatalogID, data, "catalogId")
	stringattr.Get(m.OutboundAppID, data, "outboundAppId")
	stringattr.Get(m.ServerURL, data, "serverUrl")
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.OpenAPISchemaURL, data, "openApiSchemaUrl")
	return data
}

func (m *GatewayRouteModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.GatewayID, data, "gatewayId")
	stringattr.Set(&m.Type, data, "type")
	stringattr.Set(&m.Slug, data, "slug")
	stringattr.Set(&m.ResourceID, data, "resourceId")
	stringattr.Set(&m.CatalogID, data, "catalogId")
	stringattr.Set(&m.OutboundAppID, data, "outboundAppId")
	strsetattr.Set(&m.OutboundAppScopes, data, "outboundAppScopes", h)
	// The backend also returns the URL it resolved for the other types, which is not configuration.
	if m.Type.ValueString() == routeTypeCustom {
		stringattr.Set(&m.ServerURL, data, "serverUrl")
	} else {
		m.ServerURL = stringattr.Value("")
	}
	stringattr.Set(&m.Name, data, "name")
	stringattr.Set(&m.OpenAPISchemaURL, data, "openApiSchemaUrl")
}

func (m *GatewayRouteModel) Validate(h *helpers.Handler) {
	if helpers.HasUnknownValues(m.Type) {
		return
	}
	fields := []struct {
		name      string
		value     stringattr.Type
		routeType string
		required  bool
	}{
		{"resource_id", m.ResourceID, routeTypeResource, true},
		{"open_api_schema_url", m.OpenAPISchemaURL, routeTypeResource, false},
		{"catalog_id", m.CatalogID, routeTypeCatalog, true},
		{"outbound_app_id", m.OutboundAppID, routeTypeCatalog, true},
		{"server_url", m.ServerURL, routeTypeCustom, true},
	}
	routeType := m.Type.ValueString()
	for _, field := range fields {
		if field.value.IsUnknown() {
			continue
		}
		isSet := field.value.ValueString() != ""
		if field.routeType == routeType && field.required && !isSet {
			h.Missing("The %s attribute is required when the route type is %s", field.name, routeType)
		}
		if field.routeType != routeType && isSet {
			h.Conflict("The %s attribute cannot be set when the route type is %s", field.name, routeType)
		}
	}
}

func (m *GatewayRouteModel) GetID() stringattr.Type {
	return m.ID
}

func (m *GatewayRouteModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *GatewayRouteModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}
