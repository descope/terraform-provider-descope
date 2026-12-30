
FamilySettings
==============



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



enabled
-------

- Type: `bool`

Whether family accounts are enabled for the project.



max_family_members
------------------

- Type: `int`
- Default: `10`

The maximum number of members in a family. The default is `10`, and `0` means there is no limit.



allow_multiple_families_users
-----------------------------

- Type: `bool`

Whether a user can belong to more than one family.
