
ResourceIDJagTarget
===================



authorization_server
--------------------

- Type: `string` (required)

The issuer of the resource's own authorization server, as an absolute URL. It becomes the audience of
the assertion.



target_tenant
-------------

- Type: `string`

The ID of the tenant as the resource's authorization server knows it. The user's current tenant ID is
used when this is empty.
