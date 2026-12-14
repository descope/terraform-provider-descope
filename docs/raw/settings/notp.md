
NOTPSettings
============



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



enable_api_access
-----------------

- Type: `bool`

Whether NOTP (WhatsApp) authentication can be used directly via API and SDK calls. This does not
affect authentication flows that are configured to use NOTP. When this is not set the current
setting is left as is, and since new projects start with it turned off, set this to `true` if you
use NOTP (WhatsApp) authentication outside of flows.



disabled
--------

- Type: `bool`

Use `enable_api_access` instead, which has the opposite meaning. Setting this to `true` will
disallow using NOTP (WhatsApp) authentication directly via API and SDK calls. This attribute cannot
be set together with `enable_api_access`.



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
