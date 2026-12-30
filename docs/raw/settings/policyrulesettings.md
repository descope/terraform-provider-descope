
PolicyRuleSettings
==================



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the
resource to be deleted and recreated.



default_action
--------------

- Type: `string` (required)

What happens to a request that no policy rule matches, either `allow` or `block`. Once a
project has a default action it can be changed but not removed. When a project has none,
creating its first policy rule sets it to `block` if the `effect` of that rule is `permit`,
even when the rule is disabled, and it stays that way after the rule is deleted. Requests
that no rule matches are then blocked, so declare this resource along with the rules to
choose the action explicitly.
