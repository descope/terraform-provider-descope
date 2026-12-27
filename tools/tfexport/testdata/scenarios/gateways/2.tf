resource "descope_gateway" "agents" {
  project_id          = descope_project.test.id
  name                = "roundtrip-agents"
  description         = "Agent tools (updated)"
  base_url            = "https://agents.example.com"
  deletion_protection = false
}

resource "descope_mcp_resource" "tools" {
  project_id          = descope_project.test.id
  name                = "roundtrip-tools"
  uris                = ["https://tools.example.com/mcp"]
  issuer_type         = "mcpServer"
  deletion_protection = false
}

resource "descope_api_resource" "orders" {
  project_id          = descope_project.test.id
  name                = "roundtrip-orders"
  uris                = ["https://orders.example.com"]
  deletion_protection = false
}

resource "descope_outbound_app" "github" {
  project_id        = descope_project.test.id
  name              = "roundtrip-github"
  client_id         = "roundtrip-client"
  authorization_url = "https://github.com/login/oauth/authorize"
  token_url         = "https://github.com/login/oauth/access_token"
  default_scopes    = ["repo"]
}

resource "descope_gateway_route" "tools" {
  project_id  = descope_project.test.id
  gateway_id  = descope_gateway.agents.id
  name        = "roundtrip-tools-v2"
  type        = "resource"
  slug        = "tools"
  resource_id = descope_mcp_resource.tools.id
}

resource "descope_gateway_route" "orders" {
  project_id          = descope_project.test.id
  gateway_id          = descope_gateway.agents.id
  name                = "roundtrip-orders"
  type                = "resource"
  slug                = "orders"
  resource_id         = descope_api_resource.orders.id
  open_api_schema_url = "https://orders.example.com/v2/openapi.json"
}

resource "descope_gateway_route" "github" {
  project_id      = descope_project.test.id
  gateway_id      = descope_gateway.agents.id
  name            = "roundtrip-github"
  type            = "catalog"
  slug            = "github"
  catalog_id      = "github"
  outbound_app_id = descope_outbound_app.github.id
}

resource "descope_gateway_route" "search" {
  project_id = descope_project.test.id
  gateway_id = descope_gateway.agents.id
  name       = "roundtrip-search"
  type       = "custom"
  slug       = "search"
  server_url = "https://search.example.com/mcp"
}
