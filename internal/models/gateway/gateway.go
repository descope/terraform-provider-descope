package gateway

import (
	"context"
	"regexp"

	"github.com/descope/terraform-provider-descope/internal/attrs/boolattr"
	"github.com/descope/terraform-provider-descope/internal/attrs/stringattr"
	"github.com/descope/terraform-provider-descope/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var GatewaySchema = schema.Schema{
	MarkdownDescription: "Manages an agent gateway in a Descope project. An agent gateway is a server that you deploy, which lets AI agents reach many MCP servers and APIs through a single MCP endpoint. Add each server or API to the gateway with a `descope_gateway_route` resource, and use the `descope_gateway_config` data source to get the configuration file for deploying it.",
	Attributes:          GatewayAttributes,
}

var baseURLValidator = stringvalidator.RegexMatches(regexp.MustCompile(`^(?i:https?)://[^/?#@\s]+$`), "must be an HTTP or HTTPS URL with only a scheme and a host, and no trailing slash")

var GatewayAttributes = map[string]schema.Attribute{
	"id":                  stringattr.Identifier(),
	"project_id":          stringattr.Required(stringplanmodifier.RequiresReplace()),
	"base_url":            stringattr.Required(baseURLValidator, stringvalidator.LengthAtMost(1000), stringplanmodifier.RequiresReplace()),
	"deletion_protection": boolattr.Nullable(),
	"name":                stringattr.Required(stringattr.StandardLenValidator),
	"description":         stringattr.Default("", stringvalidator.LengthAtMost(1000)),
	"client_id":           stringattr.Generated(),
	"client_secret":       stringattr.SecretGenerated(false),
}

type GatewayModel struct {
	ID                 stringattr.Type `tfsdk:"id"`
	ProjectID          stringattr.Type `tfsdk:"project_id"`
	BaseURL            stringattr.Type `tfsdk:"base_url"`
	DeletionProtection boolattr.Type   `tfsdk:"deletion_protection"`
	Name               stringattr.Type `tfsdk:"name"`
	Description        stringattr.Type `tfsdk:"description"`
	ClientID           stringattr.Type `tfsdk:"client_id"`
	ClientSecret       stringattr.Type `tfsdk:"client_secret"`
}

func (m *GatewayModel) Values(h *helpers.Handler) map[string]any {
	data := map[string]any{}
	stringattr.Get(m.BaseURL, data, "baseUrl")
	stringattr.Get(m.Name, data, "name")
	stringattr.Get(m.Description, data, "description")
	return data
}

func (m *GatewayModel) SetValues(h *helpers.Handler, data map[string]any) {
	stringattr.Set(&m.BaseURL, data, "baseUrl")
	stringattr.Set(&m.Name, data, "name")
	stringattr.Set(&m.Description, data, "description")
	stringattr.Set(&m.ClientID, data, "clientId")
	// Reads always return an empty clientSecret, so the value from create is kept in the state.
	stringattr.Set(&m.ClientSecret, data, "clientSecret", stringattr.SkipIfAlreadySet)
}

func (m *GatewayModel) DeletionProtectionDefault(_ context.Context) bool {
	return true
}

func (m *GatewayModel) GetID() stringattr.Type {
	return m.ID
}

func (m *GatewayModel) SetID(id stringattr.Type) {
	m.ID = id
}

func (m *GatewayModel) GetProjectID() stringattr.Type {
	return m.ProjectID
}
