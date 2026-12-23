
TokenHookSettings
=================



flow_id
-------

- Type: `string` (required)

The ID of an enabled management flow in the same project that runs before the access token is issued.
An empty string removes the hook.



grants
------

- Type: `set` of `string`

The grant types the hook runs on, one or more of `client_credentials`, `token_exchange`, `jwt_bearer`
and `refresh_token`. Required to have at least one entry when `flow_id` is set. Tokens issued by the
authorization code, device code and CIBA grant types never run the hook.



timeout_ms
----------

- Type: `int`

How long the token request waits for the flow, in milliseconds, up to `5000`. The default value `0`
waits for 2000 milliseconds.



fail_open
---------

- Type: `bool`

Whether to issue the token without the hook's changes when the flow fails or times out. By default the
token request fails instead. A request the flow rejects always fails.
