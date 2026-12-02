
DynamicRegistrationTemplate
===========================



project_id
----------

- Type: `string` (required)

The ID of the project that this template belongs to. Changing this value will require the resource
to be deleted and recreated.



name
----

- Type: `string` (required)

The name of the dynamic registration template. Must not be empty.



description
-----------

- Type: `string`

An optional description for the template. Defaults to an empty string if not provided.



login_page_url
--------------

- Type: `string`

The login page URL that clients registered with this template send users to. Must be a valid URL,
or an empty string to leave it unset.



session_settings
----------------

- Type: `object` of `dynamicregistrationtemplate.SessionSettings`

The session settings for clients registered with this template. When `enabled` is `false` the clients
use the project's session settings.



skip_consent_screen
-------------------

- Type: `bool`

Whether clients registered with this template skip the user consent screen. Defaults to `false`.



force_add_all_authorization_info
--------------------------------

- Type: `bool`

When enabled, all of the user's tenants, roles, and permissions will always be included in the
tokens issued to clients registered with this template.



tags
----

- Type: `set` of `string`

Labels for the clients registered with this template.



fallback_client_logo
--------------------

- Type: `string`

The logo to show for a registered client that doesn't provide its own, given as an image URL or a
data URI.



created_time
------------

- Type: `int`

The time the template was created, as a Unix timestamp. This value is set by the server and is
read-only.
