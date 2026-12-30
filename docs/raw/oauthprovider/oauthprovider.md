
Provider
========



id
----

- Type: `string` (required)

The OAuth provider to configure. Use one of the built-in system providers (`apple`, `discord`,
`facebook`, `github`, `gitlab`, `google`, `linkedin`, `microsoft`, `slack`) or any other value to
define a custom OAuth/OIDC provider. Changing this value will require the resource to be deleted
and recreated.



project_id
----------

- Type: `string` (required)

The ID of the project that this OAuth provider belongs to. Changing this value will require the
resource to be deleted and recreated.



disabled
--------

- Type: `bool`

Setting this to `true` will disallow using this OAuth provider directly via API and SDK calls. Note
that this does not affect authentication flows that are configured to use this provider.



client_id
---------

- Type: `string`

The client ID for the OAuth provider, used to identify the application to the provider.



client_secret
-------------

- Type: `secret`

The client secret for the OAuth provider, used to authenticate the application with the provider.



manage_provider_tokens
----------------------

- Type: `bool`

Whether to enable provider token management for this OAuth provider.



callback_domain
---------------

- Type: `string`

Use a custom domain in your OAuth verification screen.



redirect_url
------------

- Type: `string`

Users will be directed to this URL after authentication. If redirect URL is specified in the SDK/API
call, it will override this value.



prompts
-------

- Type: `list` of `string`

Custom prompts or consent screens that users may see during OAuth authentication.



allowed_grant_types
-------------------

- Type: `list` of `string`

The type of grants (`authorization_code` or `implicit`) to allow when requesting access tokens from
the OAuth provider.



scopes
------

- Type: `list` of `string`

Scopes of access that the application requests from the user's account on the OAuth provider.



merge_user_accounts
-------------------

- Type: `bool`
- Default: `true`

Whether to merge existing user accounts with new ones created through OAuth authentication.



disable_jit_updates
-------------------

- Type: `bool`

By default the user attribute mapping configuration is used to update the user's attributes
automatically during sign in. Disable this if you want this to happen only during user creation.



client_auth_method
------------------

- Type: `string`

The token endpoint client authentication method: `client_secret_basic` (credentials in the HTTP Basic auth header) or `client_secret_post` (credentials in the request body). Empty defaults to `client_secret_post`.



native_client_id
----------------

- Type: `string`

The client ID for the OAuth provider, used for Sign in with Apple in mobile apps.



native_client_secret
--------------------

- Type: `secret`

The client secret for the OAuth provider, used for Sign in with Apple in mobile apps.



strict_oidc_validation
----------------------

- Type: `bool`

Whether to send a nonce in the authorization code flow and require it in the ID token, and to reject
an ID token whose audience is not the client ID. Requires the `jwks_endpoint`, `issuer` and
`sign_algorithm` attributes in custom providers, so that the ID token is verified. Built-in providers
without a fixed issuer and published signing keys, such as `github`, `discord` and `microsoft`, don't
support it. Native and One Tap logins are not affected.



client_assertion_signing_alg
----------------------------

- Type: `string`

The algorithm that signs the private key JWT when `use_client_assertion` is enabled: `RS256` or
`RS512`. The provider must be registered with the same algorithm. Empty defaults to `RS256`.



auth_url_additional_params
--------------------------

- Type: `map` of `string`

Additional static parameters to add to the authorization request, for providers that require them,
such as `{ acr_values = "AAL3_ANY" }`.



apple_key_generator
-------------------

- Type: `object` of `oauthprovider.AppleKeyGeneratorModel`

The apple key generator object describing how to create a dynamic apple client secret for
applications.



native_apple_key_generator
--------------------------

- Type: `object` of `oauthprovider.AppleKeyGeneratorModel`

The apple key generator object describing how to create a dynamic native apple client secret for
mobile apps.



description
-----------

- Type: `string`

A brief description of the OAuth provider.



logo
----

- Type: `string`

The URL of the logo associated with the OAuth provider.



issuer
------

- Type: `string`

The issuer identifier for the OAuth provider.



authorization_endpoint
----------------------

- Type: `string`

The URL that users are redirected to for authorization with the OAuth provider.



token_endpoint
--------------

- Type: `string`

The URL where the application requests an access token from the OAuth provider.



user_info_endpoint
------------------

- Type: `string`

The URL where the application retrieves user information from the OAuth provider.



jwks_endpoint
-------------

- Type: `string`

The URL where the application can retrieve JSON Web Key Sets (JWKS) for the OAuth provider.



sign_algorithm
--------------

- Type: `string`

The algorithm the OAuth provider signs its ID tokens with, verified against the keys at the
`jwks_endpoint`: `RS256`, `RS384`, `RS512`, `PS256`, `PS384`, `PS512`, `ES256`, `ES384`, `ES512` or
`EdDSA`. It must match the algorithm the provider signs with. A new custom provider starts with
`RS256` when this attribute is omitted, and it can't be empty when `jwks_endpoint` is set. Only for
custom providers. Removing this attribute from the configuration keeps the stored value.



use_client_assertion
--------------------

- Type: `bool`

Use private key JWT (client assertion) instead of client secret.



claim_mapping
-------------

- Type: `map` of `string`

Maps OAuth provider claims to Descope user attributes.





AppleKeyGeneratorModel
======================



key_id
------

- Type: `string` (required)

The apple generator key id produced by Apple.



team_id
-------

- Type: `string` (required)

The apple generator team id assigned to the key by Apple.



private_key
-----------

- Type: `secret` (required)

The apple generator private key produced by Apple.
