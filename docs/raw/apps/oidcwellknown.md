
OIDCAppWellKnownCustomization
=============================



enabled
-------

- Type: `bool`

Setting this to `true` applies the customization to the application's discovery document. While
`false` the customization is kept but the default document is served.



hidden_fields
-------------

- Type: `set` of `string`

Fields to omit from the discovery document. Hiding a field only stops advertising it, the endpoint
or capability itself stays enabled. Supported values are `backchannel_authentication_endpoint`,
`pushed_authorization_request_endpoint`, `request_parameter_supported`, `registration_endpoint`,
`end_session_endpoint`, `introspection_endpoint`, `device_authorization_endpoint`,
`revocation_endpoint`, `userinfo_endpoint` and `backchannel_logout_supported`.



removed_values
--------------

- Type: `set` of `settings.WellKnownRemovedValues`

Values to remove from list fields in the discovery document, such as a grant type from
`grant_types_supported`. A list is never emptied, removing every value keeps the full list. Each
`field` can appear once.



scopes_supported
----------------

- Type: `object` of `settings.WellKnownValueDelta`

Scopes to add to or exclude from `scopes_supported`.



claims_supported
----------------

- Type: `object` of `settings.WellKnownValueDelta`

Claims to add to or exclude from `claims_supported`.
