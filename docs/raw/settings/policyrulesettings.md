
PolicyRuleSettings
==================



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the
resource to be deleted and recreated.



default_action
--------------

- Type: `string`

What happens to a request that no rule matches. Either `allow` or `block`. Using `block` also
blocks requests for Resources that no rule targets, including Resources that are not
registered in the project. A project starts with no default action, and creating its first
rule sets one unless it was already set: usually `block` when the oldest rule is a `permit`,
or `allow` when it is a `forbid`. Once set it can be changed but never unset, so removing
this attribute keeps the stored value. Terraform creates the rules before it updates these
settings, so in a new project the action set by the first rule applies until then.



rule_ids
--------

- Type: `list` of `string` (required)

The evaluation order of the project's rules, as a list of `descope_policy_rule` ids. The
list must include every rule in the project exactly once, or be empty when the project has
no rules. Reference the `id` attribute of
each rule resource (e.g., `descope_policy_rule.example.id`) so that Terraform orders the
operations correctly, and avoid `create_before_destroy` on rule resources, which makes
Terraform update the order before a removed rule is deleted.
