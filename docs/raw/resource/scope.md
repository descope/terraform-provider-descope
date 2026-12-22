
ResourceScope
=============



name
----

- Type: `string` (required)

A name for the scope, which is the value clients request. It can only contain printable ASCII characters,
without spaces, double quotes or backslashes.



description
-----------

- Type: `string`

A description for the scope, shown to users on the consent screen.



optional
--------

- Type: `bool`

Whether this scope is optional. When `false`, the scope is mandatory and must be granted during
authorization. When `true`, the user may choose to withhold it.



values
------

- Type: `list` of `string`

What the scope maps to. For a permission scope, the IDs of the roles and permissions that the scope grants,
such as `descope_role.viewer.id` or `descope_permission.read_orders.id`. For a connection scope, values of
the form `<outbound app id>:<scope>`, or `<outbound app id>:*` for every scope of an API key connection.
