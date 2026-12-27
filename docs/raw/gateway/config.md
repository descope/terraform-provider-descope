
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

The configuration file to deploy the gateway with, in YAML format. The client ID and secret are not
included. The file has placeholders for them, and you provide the actual values by setting the
`DESCOPE_INBOUND_APP_CLIENT_ID` and `DESCOPE_INBOUND_APP_CLIENT_SECRET` environment variables in the
deployment. Use the `client_id` and `client_secret` attributes of the `descope_gateway` resource for
their values.
