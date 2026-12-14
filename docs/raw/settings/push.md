
PushSettings
============



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



enable_api_access
-----------------

- Type: `bool`

Whether push authentication can be used directly via API and SDK calls. This does not affect
authentication flows that are configured to use push authentication. When this is not set the
current setting is left as is, and since new projects start with it turned off, set this to `true`
if you use push authentication outside of flows.



disabled
--------

- Type: `bool`

Use `enable_api_access` instead, which has the opposite meaning. Setting this to `true` will
disallow using push authentication directly via API and SDK calls. This attribute cannot be set
together with `enable_api_access`.



apple_connector_id
------------------

- Type: `string`

The ID of an APN connector to use for sending push notifications to iOS devices. An empty value (the default) means none.



android_connector_id
--------------------

- Type: `string`

The ID of an FCM connector to use for sending push notifications to Android devices. An empty value (the default) means none.
