
SessionSettings
===============



enabled
-------

- Type: `bool`

Whether to override the project's session settings for dynamically registered clients.



refresh_token_expiration
------------------------

- Type: `duration`

The expiration duration for refresh tokens issued to dynamically registered clients.



session_token_expiration
------------------------

- Type: `duration`

The expiration duration for session tokens issued to dynamically registered clients. Must be between 3 minutes and 30 days.



key_session_token_expiration
----------------------------

- Type: `duration`

The expiration duration for access key session tokens issued to dynamically registered clients.



user_template_id
----------------

- Type: `string`

The ID of the JWT template to use for user JWTs issued to dynamically registered clients.



key_template_id
---------------

- Type: `string`

The ID of the JWT template to use for access key JWTs issued to dynamically registered clients.



enable_inactivity
-----------------

- Type: `bool`

Whether a refresh token that goes unused for the `inactivity_time` duration is rejected, requiring the client to authorize again. Only applies when `enabled` is `true`.



inactivity_time
---------------

- Type: `duration`

How long a dynamically registered client may stay unused before its refresh token is rejected, when `enable_inactivity` is `true`. Must be longer than the session token expiration.
