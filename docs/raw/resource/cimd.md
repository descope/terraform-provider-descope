
ResourceCIMD
============



domain_policies
---------------

- Type: `list` of `resource.ResourceCIMDDomainPolicy` (required)

The domains that a client's metadata document can be served from, checked in order. The first policy
whose pattern matches decides whether the client is allowed, and a client that matches none is refused.
At least one is required, and at most 100.





ResourceCIMDDomainPolicy
========================



domain_pattern
--------------

- Type: `string` (required)

The domain to match. A plain domain such as `example.com` matches only that domain, `*.example.com` matches
it and all of its subdomains, and `*` matches every domain. A pattern that starts with `https://` is matched
against the whole URL of the metadata document instead, where a `*` stands for any part of one path segment.



enabled
-------

- Type: `bool` (required)

Whether clients whose metadata document is served from a matching domain are allowed. Use `false` to
refuse a domain that a later, broader policy would allow.
