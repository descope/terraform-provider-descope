
EmailVerificationSettings
=========================



project_id
----------

- Type: `string` (required)

The ID of the project that these settings belong to. Changing this value will require the resource
to be deleted and recreated.



enabled
-------

- Type: `bool`

Whether the email verification API & SDK setting is on. Flows can use the email verification actions
whether or not it is on. Email verification is in beta and can only be enabled for projects it is
available to.
