
OTPSettings
===========



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



enable_api_access
-----------------

- Type: `bool`

Whether OTP authentication can be used directly via API and SDK calls. This does not affect
authentication flows that are configured to use OTP. When this is not set the current setting is
left as is, and since new projects start with it turned off, set this to `true` if you use OTP
authentication outside of flows.



disabled
--------

- Type: `bool`

Use `enable_api_access` instead, which has the opposite meaning. Setting this to `true` will
disallow using OTP authentication directly via API and SDK calls. This attribute cannot be set
together with `enable_api_access`.



domain
------

- Type: `string`

The domain to embed in OTP messages.



expiration_time
---------------

- Type: `duration`

The amount of time that an OTP code will be valid for.



email_connector_id
------------------

- Type: `string`

The ID of an email connector to use for sending emails. An empty value (the default) selects the built-in Descope delivery service.



text_connector_id
-----------------

- Type: `string`

The ID of an SMS connector to use for sending text messages. An empty value (the default) selects the built-in Descope delivery service.



voice_connector_id
------------------

- Type: `string`

The ID of a voice call connector to use for making voice calls. An empty value (the default) selects the built-in Descope delivery service.



email_template_id
-----------------

- Type: `string`

The ID of the email template to send to users, taken from a `descope_email_template` resource with
its `method` set to `otp`. An empty value (the default) selects the built-in System template.



external_email_template_id
--------------------------

- Type: `string`

The ID of an email template hosted by the email connector's provider, to send instead of a Descope template. An
empty value (the default) sends the Descope template selected by `email_template_id`.



text_template_id
----------------

- Type: `string`

The ID of the text template to send to users, taken from a `descope_text_template` resource with
its `method` set to `otp`. An empty value (the default) selects the built-in System template.



voice_template_id
-----------------

- Type: `string`

The ID of the voice template to use in calls to users, taken from a `descope_voice_template` resource
with its `method` set to `otp`. An empty value (the default) selects the built-in System template.
