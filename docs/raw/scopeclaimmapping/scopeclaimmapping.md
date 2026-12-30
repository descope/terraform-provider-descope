
ProjectScopeClaimMapping
========================



project_id
----------

- Type: `string` (required)

The ID of the project that this scope claim mapping belongs to. Changing this value will require the
resource to be deleted and recreated.



mappings
--------

- Type: `list` of `scopeclaimmapping.ProjectScopeClaimEntry`

The ordered list of scopes and the claims each one adds, replacing the project's entire mapping. When two
entries set the same claim, the one later in the list wins. Leaving this empty clears the mapping.





ProjectScopeClaimEntry
======================



scope
-----

- Type: `string` (required)

The name of the scope.



claims
------

- Type: `map` of `string`

The claims the scope adds, mapping each claim name to either a fixed text or a `{{...}}` template that is
resolved when the token is generated, such as `{{user.email}}`.



description
-----------

- Type: `string`

A note shown in the Descope console. It has no effect on tokens.



claim_targets
-------------

- Type: `set` of `scopeclaimmapping.ProjectScopeClaimTarget`

Narrows which tokens specific claims are written to. A claim that isn't listed here is written to every token.
List each claim at most once, and only claims that are also set in `claims`.



add_to_new_applications
-----------------------

- Type: `bool`

Whether to add this scope to every OIDC application and inbound application created from now on, as an entry
that takes its claims from this mapping. Changing this value never affects applications that already exist. It has
no effect on applications created by the `descope_inbound_app` resource: add the scope to such an application's own
`scope_claim_mapping` with `use_project_mapping = true` instead. OIDC applications created by the
`descope_oidc_app` resource do get the scope.





ProjectScopeClaimTarget
=======================



claim
-----

- Type: `string` (required)

The name of the claim, as it appears in `claims`.



tokens
------

- Type: `set` of `string` (required)

The tokens the claim is written to. The supported values are `accessToken`, `idToken` and `userInfo`. An
empty set writes the claim to every token.
