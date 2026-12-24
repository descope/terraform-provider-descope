
GatewayConfig
=============



project_id
----------

- Type: `string` (required)

The ID of the Descope project that the gateway belongs to.



gateway_id
----------

- Type: `string` (required)

The ID of the gateway whose configuration file you want to read.



yaml
----

- Type: `string`

The configuration file to deploy the gateway with, in YAML format. The client secret is not
included. The file has a placeholder for it, and you provide the actual value to the deployment
using the `client_secret` attribute of the `descope_gateway` resource.
