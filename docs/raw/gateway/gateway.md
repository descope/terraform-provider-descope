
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

The public URL where you deploy the gateway, for example `https://gateway.example.com`. Only include
the scheme and host, without a path or a trailing slash. Agents connect to the gateway by adding
`/mcp` to this URL. Changing this value deletes the gateway and creates a new one, with a new client
ID and secret.



deletion_protection
-------------------

- Type: `bool`

Prevents the gateway from being destroyed or replaced by accident. Deleting a gateway also deletes
its routes and the credentials used by its deployment, so this protection is on by default. If you
do want to destroy or replace the gateway, for example in a test environment, set this attribute to
`false` and apply that change first.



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

The client ID that the deployed gateway uses to authenticate with Descope.



client_secret
-------------

- Type: `secret`

The client secret that the deployed gateway uses to authenticate with Descope. Descope only returns
the secret once, when the gateway is created. If you import an existing gateway this value is empty.
