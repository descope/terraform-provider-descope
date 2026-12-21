
ResourceKeySessionSettings
==========================



key_template_id
---------------

- Type: `string`

The ID of the JWT template to use for the JWTs of access keys that are bound to the resource. The
project's access key JWT template is used when this is empty.



key_session_token_expiration
----------------------------

- Type: `duration`

The expiration duration for the session tokens of access keys that are bound to the resource. Must be
between 3 minutes and 30 days. The shorter of this and the project's own setting applies, and the project's
setting is used when this is not set.
