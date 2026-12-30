
SessionClassification
=====================



project_id
----------

- Type: `string` (required)

The ID of the project that the session classification belongs to. Changing this value will require
the resource to be deleted and recreated, which leaves the users assigned to the classification
without one.



name
----

- Type: `string` (required)

The name of the session classification, which is unique in the project and identifies it. Changing
this value will require the resource to be deleted and recreated, which leaves the users assigned
to the classification without one.



description
-----------

- Type: `string`

An optional description of what the session classification is for.



session_time_limit_rule
-----------------------

- Type: `string`
- Default: `"SESSION_TIME_LIMIT_RULE_UNSPECIFIED"`

How the session time limit of the assigned users is decided. Use `SESSION_TIME_LIMIT_RULE_UNSPECIFIED`
to not override it, `SESSION_TIME_LIMIT_RULE_MIN_OF_TENANTS` for the shortest limit among all the
tenants the user belongs to, `SESSION_TIME_LIMIT_RULE_PROJECT_SETTINGS` for the project's session time
limit, or `SESSION_TIME_LIMIT_RULE_CURRENT_TENANT` for the limit of the tenant the session is
currently in. With `SESSION_TIME_LIMIT_RULE_CURRENT_TENANT`, the assigned users also lose the ability to
switch tenants within a session: once a session has a current tenant, selecting another one is refused,
even one they belong to.



access_all_tenants
------------------

- Type: `bool`

Whether the assigned users may access every tenant in the project, regardless of the tenants they
are explicitly assigned to.



max_concurrent_sessions
-----------------------

- Type: `int`

The maximum number of concurrent sessions for each assigned user, which overrides the project's limit
whether it's higher or lower. The default of `0` means unlimited, so it lifts the project's limit for
these users rather than inheriting it. A value above the maximum that the project's own concurrent
session limit accepts is saved but not honored: the assigned users are still held to that maximum. Use
`0` for no limit.



created_time
------------

- Type: `int`

The creation time of the session classification as a Unix timestamp.
