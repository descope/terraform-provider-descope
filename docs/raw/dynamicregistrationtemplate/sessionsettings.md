
SessionSettings
===============



enabled
-------

- Type: `bool`

Whether to override the project's session settings. When `false`, every other session setting is ignored
and the project's session settings apply.



refresh_token_expiration
------------------------

- Type: `duration`

The expiration duration for refresh tokens issued to registered clients. Set to `0 seconds` to use the
project's refresh token expiration.



session_token_expiration
------------------------

- Type: `duration`

The expiration duration for session tokens issued to registered clients. Must be between 3 minutes and
30 days, or `0 seconds` to use the project's session token expiration.



key_session_token_expiration
----------------------------

- Type: `duration`

The expiration duration for access key session tokens. Set to `0 seconds` to use the project's value.



user_template_id
----------------

- Type: `string`

The ID of the JWT template to use for user JWTs issued to registered clients.



key_template_id
---------------

- Type: `string`

The ID of the JWT template to use for access key JWTs issued to registered clients.



enable_inactivity
-----------------

- Type: `bool`

Whether a refresh token is rejected after it goes unused for `inactivity_time`, so the client must
authorize again. Only applies when `enabled` is `true`, otherwise the project's session inactivity applies.



inactivity_time
---------------

- Type: `duration`

How long a registered client may stay unused before its refresh token is rejected. Must be set when
`enable_inactivity` is `true`.
