
PolicyRule
==========



project_id
----------

- Type: `string` (required)

The ID of the project that this rule belongs to. Changing this value will require the
resource to be deleted and recreated.



name
----

- Type: `string` (required)

A name for the rule.



description
-----------

- Type: `string`

An optional description of what the rule is for.



enabled
-------

- Type: `bool`

Whether the rule is evaluated. A disabled rule is skipped, so set this to `true` for the
rule to take effect.



rule_family
-----------

- Type: `string` (required)

The family of the rule. One of `resource_access`, `outbound_access` or `token_exchange`. The
`action_kinds` attribute, not the family, decides which requests the rule applies to. A
`token_exchange` rule that permits needs at least one grant.



action_kinds
------------

- Type: `set` of `string` (required)

The requests the rule applies to, at least one of `user_access` (an app asks for access on
behalf of a user), `client_access` (client credentials or a JWT bearer assertion),
`exchange_token` (token exchange) or `fetch_outbound_token` (an app gets the token of an
outbound app). A condition on `request.ip` allows only `client_access` and `exchange_token`.



effect
------

- Type: `string` (required)

Whether a request that matches the rule is allowed (`permit`) or blocked (`forbid`).



principal_type
--------------

- Type: `string` (required)

Who makes the request. One of `any`, `client` or `user`. The app makes the request even when
it acts for a user, so to limit users, use `client` or `any` with conditions on the `user.`
keys. Those conditions never match a `client_access` request, which has no user data. The
`user` value is rejected unless it is enabled for the project.



principal_ids
-------------

- Type: `set` of `string`

The IDs of the apps (when `principal_type` is `client`) or users the rule applies to. Leave
empty to apply the rule to all of them.



resource_targets
----------------

- Type: `list` of `policyrule.PolicyRuleResourceTarget` (required)

The Resources the rule applies to, at least one. Use `[{ type = "any" }]` for every
Resource.



grants
------

- Type: `list` of `policyrule.PolicyRuleGrant`

What a `permit` rule gives to a request it matches. Each grant needs at least one of
`scopes`, `allowed_audiences` or `all_scopes`.



conditions
----------

- Type: `list` of `policyrule.PolicyRuleCondition`

The conditions that must all match for the rule to apply, up to 255. A rule with no
conditions applies to every request that matches its other attributes.



expire_time
-----------

- Type: `int`

The time after which the rule is no longer evaluated, in seconds since the Unix epoch. Set
to `0` for a rule that never expires.



created_time
------------

- Type: `int`

The time the rule was created, in seconds since the Unix epoch.





PolicyRuleResourceTarget
========================



type
----

- Type: `string` (required)

The type of the Resources to match. One of `api`, `mcp`, `outbound_app` or `any`. Every type
other than `any` needs either `ids` or `all_of_type`.



all_of_type
-----------

- Type: `bool`

Whether to match every Resource of the type. This is rejected unless it is enabled for the
project.



ids
----

- Type: `set` of `string`

The IDs of the Resources to match.





PolicyRuleGrant
===============



scopes
------

- Type: `set` of `string`

The scopes the rule grants. A requested scope that is not listed is left out, or fails the
request, depending on the kind of request: it fails token exchange, client credentials and
getting the token of an outbound app. The app's own scopes are normally not limited. When no grant of the rule has scopes, the
rule does not restrict them.



allowed_audiences
-----------------

- Type: `set` of `string`

The audiences the rule grants.



all_scopes
----------

- Type: `bool`

Whether to grant every scope the request asks for, whatever `scopes` lists.





PolicyRuleCondition
===================



key
----

- Type: `string` (required)

What the condition checks. One of `user.roles` (role IDs, not names), `user.permissions`
(permission names), `user.tenantIds`, `user.selectedTenantId`, `user.idpGroups` (values are
`tenantId:groupId`), `client.tags`, `client.name`, `client.clientId`, `client.status`,
`client.registrationType`, `client.clientType`, `client.isPoppy`, `request.ip`, or an
attribute under `user.customAttributes.`, `client.customAttributes.` or `jwtClaims.`. A
condition whose key has no value in the request never matches: `user.` keys are missing from
`client_access` requests, and `jwtClaims.` keys exist only in `exchange_token` requests.



operator
--------

- Type: `string` (required)

How the key is compared with the value. One of `equal`, `notEqual`, `contains`,
`notContains`, `in` or `notIn`. The `user.roles`, `user.permissions`, `user.tenantIds`,
`user.idpGroups` and `client.tags` keys are lists, so do not use `equal` or `notEqual` with
them: `equal` never matches a list and `notEqual` always does. The `request.ip` key also
takes `inCidr` and `notInCidr`, but not `contains` or `notContains`. The `client.isPoppy`
key takes only `equal` and `notEqual`.



value
-----

- Type: `string` (required)

The value to compare with, as a JSON document: a list for the `in` and `notIn` operators,
e.g., `jsonencode(["a", "b"])`, and otherwise a single value, e.g., `jsonencode("a")`. The
`client.isPoppy` key takes `jsonencode(true)` or `jsonencode(false)`. With the `request.ip`
key, write IP addresses in canonical form: lowercase, compressed IPv6, e.g., `2001:db8::1`,
and an IPv4-mapped IPv6 address as plain IPv4. CIDR values for `inCidr` and `notInCidr` are
kept as written.
