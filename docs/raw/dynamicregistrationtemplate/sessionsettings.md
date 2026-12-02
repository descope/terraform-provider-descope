
SessionSettings
===============



enabled
-------

- Type: `bool`

Whether to override the project's session settings for clients registered with this template.



refresh_token_expiration
------------------------

- Type: `duration`

The expiration duration for refresh tokens issued to clients registered with this template.



session_token_expiration
------------------------

- Type: `duration`

The expiration duration for session tokens issued to clients registered with this template.



key_session_token_expiration
----------------------------

- Type: `duration`

The expiration duration for access key session tokens issued to clients registered with this template.



user_template_id
----------------

- Type: `string`

The ID of the JWT template to use for user JWTs issued to clients registered with this template.



key_template_id
---------------

- Type: `string`

The ID of the JWT template to use for access key JWTs issued to clients registered with this template.



enable_inactivity
-----------------

- Type: `bool`

Whether a refresh token that has not been used for `inactivity_time` is rejected, requiring the client to
authorize again. Only applies when `enabled` is `true`, otherwise the project's session inactivity settings apply.



inactivity_time
---------------

- Type: `duration`

How long a client may stay unused before its refresh token is rejected, when `enable_inactivity` is `true`.
