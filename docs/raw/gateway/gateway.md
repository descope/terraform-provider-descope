
Gateway
=======



project_id
----------

- Type: `string` (required)

The ID of the Descope project this gateway belongs to. Changing this value will require the resource
to be deleted and recreated.



base_url
--------

- Type: `string` (required)

The public URL that the gateway is deployed at, with only a scheme and a host, for example
`https://gateway.example.com`. Agents connect to the gateway at this URL followed by `/mcp`. Changing
this value will require the gateway to be deleted and recreated, with a new client ID and secret.



deletion_protection
-------------------

- Type: `bool`

Protects the gateway from being accidentally destroyed or replaced. Destroying or replacing a gateway
also deletes its routes and the client that its deployment authenticates with, so gateways are
protected by default. To allow the gateway to be destroyed or replaced, for example in ephemeral test
environments, set this attribute to `false` and apply the change first.



name
----

- Type: `string` (required)

A name for the gateway.



description
-----------

- Type: `string`

A description for the gateway.



client_id
---------

- Type: `string`

The client ID that the deployed gateway authenticates to Descope with.



client_secret
-------------

- Type: `secret`

The client secret that the deployed gateway authenticates to Descope with. It is only available when
the gateway is created by Terraform, and is empty for an imported gateway.
