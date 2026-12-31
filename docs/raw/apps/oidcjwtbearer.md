
OIDCAppJWTBearerSettings
========================



issuers
-------

- Type: `list` of `apps.OIDCAppJWTBearerIssuer`

The issuers whose tokens are accepted as assertions. Each `issuer` can appear once.



audience_to_use
---------------

- Type: `string`
- Default: `"request"`

Where the audience of the issued token comes from. One of `"request"`, `"original"` (the audience
of the assertion) or `"merged"` (both).



scope_to_use
------------

- Type: `string`
- Default: `"request"`

Where the scopes of the issued token come from. One of `"request"`, `"original"` (the scopes of the
assertion) or `"merged"` (both).



custom_claims_to_use
--------------------

- Type: `string`

Set to `"original"` to copy the custom claims of the assertion to the issued token. No custom
claims are copied when empty.





OIDCAppJWTBearerIssuer
======================



issuer
------

- Type: `string` (required)

The exact value of the `iss` claim in the issuer's assertions.



jwks_uri
--------

- Type: `string`

The URL of the issuer's signing keys. When omitted, the server looks it up in the issuer's
`/.well-known/openid-configuration` document whenever the application is saved, and the URL it
finds is reflected in this attribute.



sign_algorithm
--------------

- Type: `string`

The algorithm the assertions are signed with. One of `RS256`, `ES256`, `ES384` or `ES512`.



user_info_uri
-------------

- Type: `string`

A URL that the assertion is sent to in order to get the user's identifier, email and phone. When
empty, the user's identifier is taken from the claims of the assertion.



external_id_field_name
----------------------

- Type: `string`

The name of the field that holds the user's login ID, in the `user_info_uri` response or in the
claims of the assertion when `user_info_uri` is empty. In the claims, `sub` is used when this is
empty.
