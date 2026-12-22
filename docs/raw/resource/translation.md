
ResourceTranslation
===================



connector_id
------------

- Type: `string` (required)

The ID of the translation connector to translate with.



source_language
---------------

- Type: `string` (required)

The language that the scope descriptions are written in, as a language code such as `en`.



target_languages
----------------

- Type: `set` of `string` (required)

The languages to translate to, as language codes. At least one is required.
