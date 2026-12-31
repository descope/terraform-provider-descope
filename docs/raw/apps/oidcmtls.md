
OIDCAppMTLSClientAuthMethods
============================



tls_client_auth
---------------

- Type: `list` of `apps.OIDCAppMTLSCredential`

Certificate authorities, to accept any client certificate that one of them issued. By default,
projects only support exact client certificates, and then setting this attribute fails the apply:
use `self_signed_tls_client_auth` instead.



self_signed_tls_client_auth
---------------------------

- Type: `list` of `apps.OIDCAppMTLSCredential`

Client certificates, to accept exactly these certificates.





OIDCAppMTLSCredential
=====================



id
----

- Type: `string`

An optional identifier for the certificate. The server doesn't generate one.



name
----

- Type: `string` (required)

A name for the certificate.



subject_dn
----------

- Type: `string`

The subject that the client certificate must have or end with. Only used in `tls_client_auth`.



pem
----

- Type: `string` (required)

The certificate in PEM format. In `tls_client_auth` this is the certificate of the authority that
issues the client certificates, and in `self_signed_tls_client_auth` the client certificate itself,
without its private key or a certificate chain.



created_at
----------

- Type: `int`

An optional time for when the certificate was created, as a Unix timestamp. The server doesn't fill
it in.



thumbprint
----------

- Type: `string`

The thumbprint of the certificate in `self_signed_tls_client_auth`, and empty in `tls_client_auth`.
This value is set by the server and is read-only.
