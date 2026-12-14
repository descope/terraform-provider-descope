
EmbeddedLinkSettings
====================



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



enable_api_access
-----------------

- Type: `bool`

Whether embedded link authentication can be used directly via API and SDK calls. This does not
affect authentication flows that are configured to use embedded links. When this is not set the
current setting is left as is, and since new projects start with it turned off, set this to `true`
if you use embedded link authentication outside of flows.



disabled
--------

- Type: `bool`

Use `enable_api_access` instead, which has the opposite meaning. Setting this to `true` will
disallow using embedded link authentication directly via API and SDK calls. This attribute cannot be
set together with `enable_api_access`.



expiration_time
---------------

- Type: `duration`

How long the embedded link remains valid before it expires.
