
GatewayConfig
=============



project_id
----------

- Type: `string` (required)

The ID of the Descope project that the gateway belongs to.



gateway_id
----------

- Type: `string` (required)

The ID of the gateway to read the configuration file of.



yaml
----

- Type: `string`

The configuration file for the deployed gateway, in YAML format. It has a placeholder for the client
secret and never the secret itself, which the deployment gets separately from the `client_secret`
attribute of the `descope_gateway` resource.
