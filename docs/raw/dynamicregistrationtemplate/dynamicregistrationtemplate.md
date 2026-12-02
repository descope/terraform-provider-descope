
DynamicRegistrationTemplate
===========================



project_id
----------

- Type: `string` (required)

The ID of the project that this dynamic registration template belongs to. Changing this value will require
the resource to be deleted and recreated.



name
----

- Type: `string` (required)

A name for the dynamic registration template.



description
-----------

- Type: `string`

An optional description for the dynamic registration template.



login_page_url
--------------

- Type: `string`

The URL of the login page that clients registered with this template send users to.



session_settings
----------------

- Type: `object` of `dynamicregistrationtemplate.SessionSettings`

Session settings for the clients registered with this template, overriding the project's session settings
when `enabled` is `true`.



skip_consent_screen
-------------------

- Type: `bool`

Whether clients registered with this template skip the consent screen.



force_add_all_authorization_info
--------------------------------

- Type: `bool`

Whether to always add all the authorization information, such as roles and permissions, to the tokens
issued to clients registered with this template.



tags
----

- Type: `set` of `string`

A set of tags to apply to the clients registered with this template.



fallback_client_logo
--------------------

- Type: `string`

The URL of a logo to show for clients registered with this template that do not provide their own.



created_time
------------

- Type: `int`

The time the dynamic registration template was created, as a Unix timestamp. This value is set by the
server and is read-only.
