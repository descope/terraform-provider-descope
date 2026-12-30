
OutboundApp
===========



id
----

- Type: `string`

The ID of the outbound application. Set it to create the application under an ID of your choosing,
for example one that the application calling Descope looks the application up by, or leave it out to
let Descope generate one. A chosen ID has 1 to 30 lowercase letters, digits or hyphens. Changing this
value will require the resource to be deleted and recreated.



project_id
----------

- Type: `string` (required)

The ID of the Descope project this outbound application belongs to. Changing this value will
require the resource to be deleted and recreated.



name
----

- Type: `string` (required)

A name for the outbound application.



description
-----------

- Type: `string`

A description for the outbound application.



logo
----

- Type: `string`

A URL for an image to display as the outbound application's logo.



app_type
--------

- Type: `string`
- Default: `"oauth"`

The kind of credential this application holds. Use `oauth` for an application that runs the OAuth
flow, so that Descope obtains and refreshes tokens on the user's behalf, or `apikey` for an
application whose tokens are uploaded directly and never refreshed.



client_id
---------

- Type: `string`

The OAuth client ID issued by the third party provider.



client_secret
-------------

- Type: `secret`

The OAuth client secret issued by the third party provider. The Descope API never returns this
value, so it cannot be read back and is not verified against the server. Omitting the field leaves
any previously stored secret in place, while setting it to a new value replaces it. An empty
string is not accepted.



use_dcr
-------

- Type: `bool`

Whether Descope registers itself as a client with the provider using OAuth Dynamic Client
Registration when the outbound application is created. The registration fills in the `client_id`,
`client_secret`, `authorization_url`, `token_url`, `revocation_url`, `default_scopes` and `pkce`
fields, so they cannot be set when creating the application. Registration only happens on creation,
so this cannot be enabled on an existing outbound application.



dcr_url
-------

- Type: `string`

The URL of the provider's protected resource, such as an MCP server, or of its authorization
server, used to discover the registration endpoint when `use_dcr` is enabled. This cannot be
changed on an existing outbound application.



discovery_url
-------------

- Type: `string`

The provider's OpenID Connect discovery endpoint, used to look up its other endpoints.



authorization_url
-----------------

- Type: `string`

The provider's authorization endpoint, which users are redirected to in order to grant consent.



authorization_url_params
------------------------

- Type: `map` of `string`

Additional query parameters to append to the authorization request, for providers that require
them.



token_url
---------

- Type: `string`

The provider's token endpoint, used to exchange an authorization code and to refresh tokens.



token_url_params
----------------

- Type: `map` of `string`

Additional query parameters to append to the token request, for providers that require them.



token_endpoint_auth_method
--------------------------

- Type: `string`

How Descope authenticates to the provider's token endpoint. Use `client_secret` to send the
`client_secret` value, or `private_key_jwt` to sign an RFC 7523 client assertion with the project's
signing key, which is published in the project's JWKS. Leaving this empty is the same as
`client_secret`.



token_endpoint_auth_signing_alg
-------------------------------

- Type: `string`

The algorithm used to sign the client assertion, either `RS256` or `RS512`. This is ignored unless
`token_endpoint_auth_method` is `private_key_jwt`. Leaving this empty is the same as `RS256`.



revocation_url
--------------

- Type: `string`

The provider's token revocation endpoint.



default_scopes
--------------

- Type: `set` of `string`

The scopes requested from the provider when no scopes are given for a specific connection.



default_redirect_url
--------------------

- Type: `string`

The URL that users are returned to once they have finished granting or denying consent at the
provider. This can be overridden per connection.



callback_domain
---------------

- Type: `string`

The domain that the provider redirects back to after consent. Leave this empty to use the project's
configured domain.



pkce
----

- Type: `bool`

Whether to use PKCE when exchanging the authorization code, which is required by some providers and
recommended by all of them.



use_nonce
---------

- Type: `bool`

Whether to send a nonce on the authorization request and require the token response to carry an ID
token with the same nonce.



access_type
-----------

- Type: `string`

Whether the provider should issue a refresh token alongside the access token. Use `offline` to
request one, so that Descope can keep the connection alive without the user present, or `online`
for an access token only.



prompt
------

- Type: `set` of `string`

How the provider should behave when the user is already signed in. Common values are `none`,
`login`, `consent` and `select_account`.
