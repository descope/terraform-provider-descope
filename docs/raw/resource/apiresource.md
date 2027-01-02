
APIResource
===========



project_id
----------

- Type: `string` (required)

The ID of the Descope project this API resource belongs to. Changing this value will require the
resource to be deleted and recreated.



deletion_protection
-------------------

- Type: `bool`

Protects the API resource from being accidentally destroyed or replaced. Destroying or
replacing an API resource also deletes the resource policies that refer to it and breaks the
clients and access keys that request it as their audience, so API resources are protected by
default. To allow the resource to be destroyed or replaced, for example in ephemeral test
environments, set this attribute to `false` and apply the change first.



name
----

- Type: `string` (required)

A name for the API resource.



description
-----------

- Type: `string`

A description for the API resource.



uris
----

- Type: `list` of `string` (required)

The URIs that identify the resource, which clients request as the audience of their access tokens. At least
one is required, and each must be unique in the project. The scheme and host are case insensitive and a
trailing slash is ignored, so two URIs that differ only in those are the same audience and are rejected.



permissions_scopes
------------------

- Type: `list` of `resource.ResourceScope`

A list of permission scopes that clients can request for the resource. Permission scopes provide a client
with the ability to act on behalf of a user based on their roles and permissions.



connections_scopes
------------------

- Type: `list` of `resource.ResourceScope`

A list of connection scopes that clients can request for the resource. Connection scopes provide a client
with the ability to access external tokens based on the mapped scopes.



translation
-----------

- Type: `object` of `resource.ResourceTranslation`

Translates the descriptions of the resource's scopes that users see on the consent screen. Scope names are
never translated. Translation is off when this attribute is not set.



rar_schemas
-----------

- Type: `list` of `resource.ResourceRARSchema`

The authorization details types that clients can request for the resource with Rich Authorization Requests
(RFC 9396). Every URI of the resource must be an absolute URL when any are set.



id_jag_target
-------------

- Type: `object` of `resource.ResourceIDJagTarget`

Makes the resource a target for identity assertion authorization grants (ID-JAG), so that a client can
exchange a user's token for an assertion to present to the resource's own authorization server. The
resource is not a target when this attribute is not set.



session_settings
----------------

- Type: `object` of `resource.ResourceKeySessionSettings`

Overrides the project's session settings for access keys that are bound to the resource. The project's
settings are used when this attribute is not set.
