
ResourceDynamicRegistration
===========================



flow_id
-------

- Type: `string`

The ID of a flow to run whenever a client registers. No flow runs when this is empty.



disable_approved_scopes_as_default
----------------------------------

- Type: `bool`

Whether a client that registers without requesting any scopes gets none. When `false`, such a client
gets all of the resource's connection scopes.
