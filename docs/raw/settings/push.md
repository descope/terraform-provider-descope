
PushSettings
============



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



disabled
--------

- Type: `bool`

Setting this to `true` will disallow using push authentication directly via API and SDK calls. Note
that this does not affect authentication flows that are configured to use push authentication.



apple_connector_id
------------------

- Type: `string`

The ID of an APN connector to use for sending push notifications to iOS devices. An empty value (the default) means none.



android_connector_id
--------------------

- Type: `string`

The ID of an FCM connector to use for sending push notifications to Android devices. An empty value (the default) means none.
