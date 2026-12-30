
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

Whether the rule is evaluated. A disabled rule is skipped, and a rule is disabled unless
this is set to `true`.



rule_family
-----------

- Type: `string` (required)

The family of the rule. One of `resource_access`, `outbound_access` or `token_exchange`. The
`action_kinds` attribute, not the family, decides which requests the rule applies to. A
`token_exchange` rule that permits needs at least one grant.



action_kinds
------------

- Type: `set` of `string` (required)

The requests the rule applies to, at least one. `user_access` is an app that asks for access
on behalf of a user, `client_access` is client credentials or a JWT bearer assertion,
`exchange_token` is a token exchange, and `fetch_outbound_token` is an app that gets the
token of an Outbound App. A rule with a `request.ip` condition can only have `client_access`
and `exchange_token`.



effect
------

- Type: `string` (required)

Whether the rule allows or denies the requests it matches, either `permit` or `forbid`. A
`forbid` rule is rejected unless it is enabled for the project.



principal_type
--------------

- Type: `string` (required)

Who the rule applies to. One of `any`, `client` or `user`. A `user` rule is rejected unless
it is enabled for the project.



principal_selector
------------------

- Type: `set` of `string`

The IDs of the apps, when `principal_type` is `client`, or of the users that the rule
applies to. The rule applies to all of them when this is empty.



resource_targets
----------------

- Type: `list` of `policyrule.PolicyRuleResourceTarget` (required)

The Resources the rule applies to, at least one target. Use `[{ type = "any" }]` for every
Resource.



grants
------

- Type: `list` of `policyrule.PolicyRuleGrant`

What a `permit` rule gives to a request it matches. Each grant needs at least one of
`scopes`, `allowed_audiences` or `all_scopes`. Leave `grants` out for a rule that only
permits access.



conditions
----------

- Type: `list` of `policyrule.PolicyRuleCondition`

The conditions that must all match for the rule to apply, up to 255.



expire_time
-----------

- Type: `int`

The time after which the rule is no longer evaluated, in seconds since the Unix epoch. Set
to `0` for a rule that never expires.



evaluation_order
----------------

- Type: `int`

The position of the rule in the evaluation order, where `1` is evaluated first. Moving a
rule shifts the ones between its old and new positions. When this is not set the server
assigns the position, and removing it keeps the current one. To manage the order, set it on
every rule of the project, with consecutive numbers that start at `1`, and use `depends_on`
so that each rule is created after the one before it. Reordering existing rules can take
more than one apply: a rule whose number didn't change can be shifted by the moves of other
rules, and the first matching rule decides, so repeat `terraform apply` until it reports no
changes.



created_time
------------

- Type: `int`

The time the rule was created, in seconds since the Unix epoch.





PolicyRuleResourceTarget
========================



type
----

- Type: `string` (required)

The type of the Resources to match. One of `api`, `mcp`, `outbound_app` or `any`, which
matches every Resource. Any other type needs either `ids` or `all_of_type`, and matches
nothing without them.



all_of_type
-----------

- Type: `bool`

Whether to match every Resource of the type. This is rejected unless it is enabled for the
project.



ids
----

- Type: `set` of `string`

The IDs of the Resources to match, e.g., `descope_api_resource.example.id`.





PolicyRuleGrant
===============



scopes
------

- Type: `set` of `string`

The scopes the rule grants. A request that names scopes gets only those of them that are
listed here. When no grant of the rule has scopes, the rule does not restrict them.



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

What the condition checks. One of `user.roles`, `user.permissions`, `user.tenantIds`,
`user.selectedTenantId`, `user.idpGroups` (its values have the form `tenantId:groupId`),
`client.tags`, `client.name`, `client.clientId`, `client.status`, `client.registrationType`,
`client.clientType`, `client.isPoppy` or `request.ip`, or an attribute under
`user.customAttributes.`, `client.customAttributes.` or `jwtClaims.`.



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

The value to compare with, encoded as JSON with the `jsonencode` function. This is a list
for the `in` and `notIn` operators, e.g., `jsonencode(["admin", "editor"])`, and a single
value otherwise, e.g., `jsonencode("admin")`. The `client.isPoppy` key takes
`jsonencode(true)` or `jsonencode(false)`. With the `request.ip` key, write IP addresses in
their canonical form: IPv6 in lowercase and compressed, e.g., `2001:db8::1`, and an IPv4
address in dotted form, e.g., `192.0.2.1` and not `::ffff:192.0.2.1`. Any other spelling
fails the apply. The CIDR ranges of `inCidr` and `notInCidr` are kept as written.
