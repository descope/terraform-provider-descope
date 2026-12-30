
GatewayRoute
============



project_id
----------

- Type: `string` (required)

The ID of the Descope project this route belongs to. Changing this value will require the resource to
be deleted and recreated.



gateway_id
----------

- Type: `string` (required)

The ID of the gateway this route belongs to. Changing this value deletes the route and creates a new
one.



type
----

- Type: `string` (required)

The kind of server the route connects to. Use `resource` to connect to an MCP server or API that is
defined as a resource in your project, in which case the gateway calls it with a Descope token. Use
`catalog` to connect to an MCP server from the Descope catalog, using a token that the user granted
through an outbound app. Use `custom` to connect to any other MCP server, which the gateway calls
without any credentials. Changing this value deletes the route and creates a new one.



slug
----

- Type: `string` (required)

A short name that identifies the route in its gateway. It is used in the URL of the route, and it is
added to the start of the names of its tools. Each route in a gateway must have a different slug,
with up to 63 lowercase letters, digits, hyphens or periods. Changing this value deletes the route
and creates a new one.



resource_id
-----------

- Type: `string`

The ID of the `descope_mcp_resource` or `descope_api_resource` to connect to. This is required when
`type` is `resource`, and cannot be set for other types. Changing this value deletes the route and
creates a new one. The route saves the URL of the resource when it is created. If you change the
`uris` of the resource later, the route keeps using the old URL until it is recreated. The example
above shows how to have Terraform do this for you with `replace_triggered_by`.



catalog_id
----------

- Type: `string`

The ID of the MCP server in the Descope catalog, for example `amplitude`, `asana`, `github`,
`hubspot`, `linear`, `notion`, `paypal`, `salesforce`, `salesforce-sandbox`, `sentry` or `stripe`.
You can also use servers that were added to the catalog after this version of the provider was
released. This is required when `type` is `catalog`, and cannot be set for other types. Changing
this value deletes the route and creates a new one.



outbound_app_id
---------------

- Type: `string`

The ID of the `descope_outbound_app` that provides the user's token for the catalog server. If the
app uses OAuth it must have at least one scope in `default_scopes`. This is required when `type` is
`catalog`, and cannot be set for other types. Changing this value deletes the route and creates a
new one. The route saves the `default_scopes` of the app when it is created. If you change them
later, the route keeps using the old scopes until it is recreated, or saved in the Descope console.
The example above shows how to have Terraform recreate it for you with `replace_triggered_by`.



outbound_app_scopes
-------------------

- Type: `set` of `string`

The outbound app scopes saved on the route. They are copied from the `default_scopes` of the outbound app when the
route is created, and again when it is saved in the Descope console. This is a read-only value, and it is empty when
the route has no outbound app or the app has no scopes.



server_url
----------

- Type: `string`

The URL of the MCP server to connect to. This is required when `type` is `custom`, and cannot be set
for other types. Changing this value deletes the route and creates a new one.



name
----

- Type: `string` (required)

A name for the route.



open_api_schema_url
-------------------

- Type: `string`

The URL of the OpenAPI document that describes your API. The gateway turns each operation in the
document into a tool that agents can use. This is required when `resource_id` refers to a
`descope_api_resource`, and cannot be set otherwise.
