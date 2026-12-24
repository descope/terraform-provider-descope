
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

The ID of the gateway this route belongs to. Changing this value will require the route to be deleted
and recreated.



type
----

- Type: `string` (required)

What the route connects the gateway to. Use `resource` for an MCP or API resource in the project, which
is called with a Descope token for that resource, `catalog` for an MCP server in the Descope catalog,
which is called with the user's token from an outbound app, or `custom` for any other MCP server, which
is called without credentials. Changing this value will require the route to be deleted and recreated.



slug
----

- Type: `string` (required)

A short name for the route that is unique in its gateway. It is part of the route's URL and a prefix of
the names of its tools. Must be at most 63 lowercase letters, digits, hyphens or periods. Changing
this value will require the route to be deleted and recreated.



resource_id
-----------

- Type: `string`

The ID of the `descope_mcp_resource` or `descope_api_resource` to connect to. Required when `type` is
`resource`, and cannot be set otherwise. Changing this value will require the route to be deleted and
recreated. The route copies the URL of the resource when it is created, so changing the `uris` of the resource
does not update the route. Use `replace_triggered_by` as in the example above to recreate it.



catalog_id
----------

- Type: `string`

The ID of the server in the Descope catalog to connect to, for example `amplitude`, `asana`, `github`,
`hubspot`, `linear`, `notion`, `paypal`, `salesforce`, `salesforce-sandbox`, `sentry` or `stripe`.
Servers that are added to the catalog later can be used without updating the provider. Required when `type` is
`catalog`, and cannot be set otherwise. Changing this value will require the route to be deleted and
recreated.



outbound_app_id
---------------

- Type: `string`

The ID of the `descope_outbound_app` that has the user's token for the catalog server. An app that
uses OAuth must have `default_scopes`, which the route takes when it is created. Required when `type`
is `catalog`, and cannot be set otherwise. Changing this value will require the route to be deleted
and recreated. The route does not follow later changes to `default_scopes`. Use `replace_triggered_by` as
in the example above to recreate it.



server_url
----------

- Type: `string`

The URL of the MCP server to connect to. Required when `type` is `custom`, and cannot be set otherwise.
Changing this value will require the route to be deleted and recreated.



name
----

- Type: `string` (required)

A name for the route.



open_api_schema_url
-------------------

- Type: `string`

The URL of the OpenAPI document that describes the API, whose operations the gateway serves as tools.
Required when `resource_id` is a `descope_api_resource`, and cannot be set otherwise.
