
OIDCAppSessionSettings
======================



refresh_token_expiration
------------------------

- Type: `duration` (required)

The expiration duration for refresh tokens issued to this application. Limited by the company's
plan.



session_token_expiration
------------------------

- Type: `duration` (required)

The expiration duration for session tokens issued to this application. Must be between 3 minutes
and 30 days, and not longer than `refresh_token_expiration`.



key_session_token_expiration
----------------------------

- Type: `duration`

The expiration duration for machine to machine tokens, issued for access keys and with the client
credentials grant type. Must be between 3 minutes and 30 days, or `0 seconds` for the system
default, which is not the project's setting.



user_template_id
----------------

- Type: `string`

The ID of the JWT template to use for user JWTs issued to this application. No template is used
when empty, even if the project has one.



key_template_id
---------------

- Type: `string`

The ID of the JWT template to use for machine to machine JWTs, issued for access keys and with the
client credentials grant type. No template is used when empty, even if the project has one.
