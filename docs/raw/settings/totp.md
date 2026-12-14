
TOTPSettings
============



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



enable_api_access
-----------------

- Type: `bool`

Whether TOTP authentication can be used directly via API and SDK calls. This does not affect
authentication flows that are configured to use TOTP. When this is not set the current setting is
left as is, and since new projects start with it turned off, set this to `true` if you use TOTP
authentication outside of flows.



disabled
--------

- Type: `bool`

Use `enable_api_access` instead, which has the opposite meaning. Setting this to `true` will
disallow using TOTP authentication directly via API and SDK calls. This attribute cannot be set
together with `enable_api_access`.



service_label
-------------

- Type: `string`

The template for the service issuer label (issuer) shown in the authenticator app.



account_label
-------------

- Type: `string`

The template for the account name shown in the authenticator app, for example `{{user.email}}`
or `{{user.customAttributes.employeeId}}`. Supports `{{user.email}}`, `{{user.phone}}`,
`{{user.name}}`, `{{user.loginId}}` and `{{user.customAttributes.<name>}}`. When empty, or when
it renders empty for a user, the user's login ID is used.
