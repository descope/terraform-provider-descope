
ResourceClientSessionSettings
=============================



refresh_token_expiration
------------------------

- Type: `duration`

The expiration duration for refresh tokens issued to the resource's clients. Must be at least 3 minutes.



session_token_expiration
------------------------

- Type: `duration`

The expiration duration for session tokens issued to the resource's clients. Must be between
3 minutes and 30 days, and no longer than `refresh_token_expiration`.



key_session_token_expiration
----------------------------

- Type: `duration`

The expiration duration for the session tokens of access keys that are bound to the resource. Must be
between 3 minutes and 30 days.



user_template_id
----------------

- Type: `string`

The ID of the JWT template to use for user JWTs issued to the resource's clients.



key_template_id
---------------

- Type: `string`

The ID of the JWT template to use for the JWTs of access keys that are bound to the resource.



enable_inactivity
-----------------

- Type: `bool`

Whether a session of one of the resource's clients expires after the user is inactive for the duration
set in `inactivity_time`.



inactivity_time
---------------

- Type: `duration`

The duration of inactivity after which a session expires. Must be longer than
`session_token_expiration`. Only used when `enable_inactivity` is `true`.
