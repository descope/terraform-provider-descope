
SSOSettings
===========



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



enable_api_access
-----------------

- Type: `bool`

Whether SSO authentication can be used directly via API and SDK calls. This does not affect
authentication flows that are configured to use SSO, or IdP-initiated logins. When this is not set
the current setting is left as is, and since new projects start with it turned off, set this to
`true` if you use SSO authentication outside of flows.



disabled
--------

- Type: `bool`

Use `enable_api_access` instead, which has the opposite meaning. Setting this to `true` will
disallow using SSO authentication directly via API and SDK calls. When both are set they cannot
contradict each other.



merge_users
-----------

- Type: `bool`

Whether to convert an existing user to an SSO-only user after a successful SSO login. When enabled, an existing member of this tenant that matches the SSO identity has their login ID replaced with the SSO login ID, instead of a separate user being created. Set `merge_users_keep_login_ids` to add the SSO login ID and keep the user's existing login IDs instead.



redirect_url
------------

- Type: `string`

The URL the end user is redirected to after a successful authentication. If one is specified
in tenant level settings or SDK/API call, they will override this value.



allow_duplicate_domains
-----------------------

- Type: `bool`

Whether to allow duplicate SSO domains across tenants.



allow_override_roles
--------------------

- Type: `bool`

Whether to allow overriding user's roles with SSO related roles.



groups_priority
---------------

- Type: `bool`

Whether to enable groups priority.



mandatory_user_attributes
-------------------------

- Type: `list` of `settings.MandatoryUserAttribute`

Define the required Descope attributes that must be populated when receiving SSO information.



limit_mapping_to_mandatory_attributes
-------------------------------------

- Type: `bool`

Mapping to attributes not specified in `mandatory_user_attributes` is not allowed.



require_sso_domains
-------------------

- Type: `bool`

When configuring SSO an SSO domain must be specified.



require_groups_attribute_name
-----------------------------

- Type: `bool`

When configuring SSO the groups attribute name must be specified.



block_if_email_domain_mismatch
------------------------------

- Type: `bool`

Whether to block SSO login if the user's email domain doesn't match the configured SSO domains.



mark_email_as_unverified
------------------------

- Type: `bool`

Whether to mark the user's email as unverified when logging in via SSO.



ignore_invalid_idp_phones
-------------------------

- Type: `bool`

When enabled, a phone number that an identity provider sends through SCIM provisioning or
the SAML or OIDC phone mapping is ignored if it is not a valid phone number, instead of being
saved on the user. A new user is created without a phone and an existing user keeps their
current phone. Each ignored number is recorded in the project's Troubleshooting logs.



allow_merge_users_with_multiple_tenants
---------------------------------------

- Type: `bool`

Whether to allow converting an existing user who is already a member of this tenant into this SSO connection even when the user also belongs to other tenants. Disabled by default because it increases the risk of cross-tenant account takeover.



merge_users_keep_login_ids
--------------------------

- Type: `bool`

When enabled together with `merge_users`, an existing user linked to SSO keeps their existing login IDs and the SSO
login ID is added to them, instead of replacing them and making the user SSO-only. Each tenant's `enforce_sso` and its
exclusions then decide who must use SSO: while `enforce_sso` is off, linked users can still log in without SSO, for
example with a password, which bypasses offboarding and MFA in the identity provider. It does not change users that
SSO or SCIM creates (see `link_users_across_tenants`). Applies only to users linked after it is enabled. Requires
`merge_users`.



link_users_across_tenants
-------------------------

- Type: `bool`

When enabled, a user that SSO or SCIM creates also keeps their original login ID (the SAML NameID, the OIDC email or
the SCIM userName, without the tenant suffix) when it is their email and the email's domain is one of the tenant's SSO
domains. A later SSO sign-in or SCIM create in another tenant that finds that
login ID links to the existing user instead of creating a separate one: the tenant and its SSO login ID are added to
the user, which keeps its other tenants and login IDs. A user is linked only when it has the same email, verified (so users that SSO or SCIM creates while `mark_email_as_unverified` is on are not linked to), and belongs to
another tenant that has the email's domain as an SSO domain, and the signing-in tenant also has that domain as an SSO
domain. Requires `merge_users`, `block_if_email_domain_mismatch` and `sso_suite_settings.force_domain_verification`.
Tenants share an SSO domain only when `allow_duplicate_domains` is enabled. Only SSO domains added after
`force_domain_verification` is enabled are verified, so review the SSO domains tenants already have before enabling this.



sso_suite_settings
------------------

- Type: `object` of `settings.SSOSuite`

Configuration block for the SSO Suite.



email_connector_id
------------------

- Type: `string`

The ID of an email connector to use for sending emails. An empty value (the default) selects the built-in Descope delivery service.



email_template_id
-----------------

- Type: `string`

The ID of the email template for SSO configuration invitation emails, taken from a
`descope_email_template` resource with its `method` set to `sso`. An empty value (the default)
selects the built-in System template.



external_email_template_id
--------------------------

- Type: `string`

The ID of an email template hosted by the email connector's provider, to send instead of a Descope template. An
empty value (the default) sends the Descope template selected by `email_template_id`.





MandatoryUserAttribute
======================



id
----

- Type: `string` (required)

The identifier for the attribute. This value is called `Machine Name` in the Descope console.



custom
------

- Type: `bool`

Whether the attribute is a custom attribute defined in addition to the default Descope user attributes.





SSOSuite
========



style_id
--------

- Type: `string`

Specifies the style ID to apply in the SSO Suite. Ensure a style with this ID exists in
the console for it to be used.



hide_sso
--------

- Type: `bool`

Setting this to `true` will hide the SSO configuration in the SSO Suite interface, for
tenants that only need to set up SCIM provisioning.



hide_scim
---------

- Type: `bool`

Setting this to `true` will hide the SCIM configuration in the SSO Suite interface.



hide_groups_mapping
-------------------

- Type: `bool`

Setting this to `true` will hide the groups mapping configuration section in the SSO Suite interface.



hide_role_mapping
-----------------

- Type: `bool`

Setting this to `true` will hide the role mapping configuration section in the SSO Suite interface.



hide_fga_mapping
----------------

- Type: `bool`

Setting this to `true` will hide the FGA mapping configuration section in the SSO Suite interface.



hide_domains
------------

- Type: `bool`

Setting this to `true` will hide the domains configuration section in the SSO Suite interface.



hide_saml
---------

- Type: `bool`

Setting this to `true` will hide the SAML configuration option.



hide_oidc
---------

- Type: `bool`

Setting this to `true` will hide the OIDC configuration option.



force_domain_verification
-------------------------

- Type: `bool`

Setting this to `true` will allow only verified domains to be used. The management API also rejects tenant SSO
domains newly added to a tenant that the tenant did not verify with a DNS TXT record.
Domains a tenant already has keep working.



support_email
-------------

- Type: `string`

Email address shown to end-users in the SSO Suite UI as a support contact.



show_help_contact
-----------------

- Type: `bool`

Whether to display the help/support contact link in the SSO Suite UI.



hide_jit_guide
--------------

- Type: `bool`

Whether to hide the JIT provisioning guide section in the SSO Suite hosted UI.



show_xaa
--------

- Type: `bool`

Whether to show the Cross-App Access (XAA) section in the SSO Suite hosted UI. Cross-App Access is opt-in: it stays hidden unless this is set.



hide_audit
----------

- Type: `bool`

Setting this to `true` will hide the audit log of SSO and SCIM events in the SSO Suite interface.



oidc_login_id_attribute
-----------------------

- Type: `string`

The identity provider claim the SSO Suite suggests as the Login ID when a tenant configures OIDC. Leave empty
to keep the default, which suggests the `sub` claim. SAML configurations are unaffected.



login_flow_id
-------------

- Type: `string`

The ID of a flow the SSO Suite shows so users can sign in when they open it without an existing session. Leave
empty to show the authentication required page instead.



login_flow_style_id
-------------------

- Type: `string`

The ID of the style to apply to the login flow. Leave empty to use the project's default flow style.
