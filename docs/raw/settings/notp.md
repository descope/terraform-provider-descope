
NOTPSettings
============



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



disabled
--------

- Type: `bool`

Setting this to `true` will disallow using NOTP (WhatsApp) authentication directly via API and SDK
calls. Note that this does not affect authentication flows that are configured to use NOTP.



expiration_time
---------------

- Type: `duration`

How long the NOTP request remains valid before it expires.



whatsapp_connector_id
---------------------

- Type: `string`

The ID of a WhatsApp chatbot connector to use for sending messages. An empty value (the default) selects the built-in Descope delivery service.



whatsapp_fallback_connector_id
------------------------------

- Type: `string`

The ID of a WhatsApp chatbot connector to retry with when sending through the primary one fails, or `Descope` to retry with the built-in Descope delivery service. An empty value (the default) means none.
