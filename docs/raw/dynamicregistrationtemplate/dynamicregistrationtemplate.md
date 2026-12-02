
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

Name of the dynamic registration template.



description
-----------

- Type: `string`

Description of the dynamic registration template.



login_page_url
--------------

- Type: `string`

The URL of the login page that dynamically registered clients send users to.



session_settings
----------------

- Type: `object` of `dynamicregistrationtemplate.SessionSettings`

Session settings for the clients that are dynamically registered with this template.



skip_consent_screen
-------------------

- Type: `bool`

Whether dynamically registered clients skip the user consent screen.



force_add_all_authorization_info
--------------------------------

- Type: `bool`

Whether to always add all of the user's authorization information to the tokens issued to dynamically registered clients.



tags
----

- Type: `set` of `string`

A set of tags for the dynamic registration template.



fallback_client_logo
--------------------

- Type: `string`

The logo shown for a dynamically registered client that doesn't provide one, as a URL or an inline image data URI.



created_time
------------

- Type: `int`

The time the dynamic registration template was created, in seconds since the Unix epoch.
