
MCPResource
===========



project_id
----------

- Type: `string` (required)

The ID of the Descope project this MCP resource belongs to. Changing this value will require the
resource to be deleted and recreated.



deletion_protection
-------------------

- Type: `bool`

Protects the MCP resource from being accidentally destroyed or replaced. Destroying or
replacing an MCP resource also deletes the clients that registered against it and the resource
policies that refer to it, so MCP resources are protected by default. To allow the resource to
be destroyed or replaced, for example in ephemeral test environments, set this attribute to
`false` and apply the change first.



name
----

- Type: `string` (required)

A name for the MCP resource.



description
-----------

- Type: `string`

A description for the MCP resource.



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



issuer_type
-----------

- Type: `string` (required)

Which issuer signs the access tokens for the resource and registers its clients. With `mcpServer` the
resource has an issuer of its own, and its clients are registered with the settings of this resource. With
`project` it uses the project's issuer, and its clients are registered with the project's settings unless
`override_project_settings` is set.



override_project_settings
-------------------------

- Type: `bool`

Whether a resource whose `issuer_type` is `project` uses its own `cimd`, template and client settings
instead of the project's. Clients still register through the project's dynamic registration settings, and
`cimd` can only narrow the domains the project allows. Has no effect when `issuer_type` is `mcpServer`.



dynamic_registration
--------------------

- Type: `object` of `resource.ResourceDynamicRegistration`

Lets clients register themselves against the resource with Dynamic Client Registration (RFC 7591).
Dynamic registration is off when this attribute is not set. It cannot be set when `issuer_type` is
`project`, as clients then register through the project's own dynamic registration settings.



cimd
----

- Type: `object` of `resource.ResourceCIMD`

Lets clients identify themselves to the resource with a Client ID Metadata Document, a URL that serves
the client's metadata. This is off when the attribute is not set. When `issuer_type` is `project` it can
only be set together with `override_project_settings`, as the project's own settings are used otherwise.



use_template
------------

- Type: `bool`

Whether clients that register against the resource get their settings from the dynamic registration
template set in `template_id`, instead of from the attributes of this resource.



template_id
-----------

- Type: `string`

The ID of the dynamic registration template to use. Required when `use_template` is `true`.



login_page_url
--------------

- Type: `string`

The URL of the page where users log in and consent when a client requests access to the resource. Must
be an absolute URL. Required when `dynamic_registration` or `cimd` is set, unless `use_template` is `true`
or `issuer_type` is `project`.



skip_consent_screen
-------------------

- Type: `bool`

Whether users are not shown the consent screen when a client requests access to the resource.



force_add_all_authorization_info
--------------------------------

- Type: `bool`

When enabled, all of the user's tenants, roles, and permissions will always be included in the tokens issued
to the resource's clients.



tags
----

- Type: `set` of `string`

A set of tags to give to the clients that register against the resource. The `gateway` tag is reserved
for resources managed by an agent gateway and cannot be used.



fallback_client_logo
--------------------

- Type: `string`

A logo to show for clients that register against the resource without one of their own, as a data URI.



session_settings
----------------

- Type: `object` of `resource.ResourceClientSessionSettings`

Overrides the project's session settings for the clients that register against the resource, and for
access keys that are bound to it. The project's settings are used when this attribute is not set.
