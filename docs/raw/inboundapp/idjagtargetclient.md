
IDJAGTargetClient
=================



target_client_id
----------------

- Type: `string`

The client ID the target authorization server knows this app by. Can be left empty for an entry that only
sets `continuation`.



continuation
------------

- Type: `bool`

Whether this app can continue a user's identity chain for the resource in this entry's key: it can present
an identity continuation assertion for a hop issued for that resource and receive an ID-JAG for its next hop.
Set it on an app that represents a gateway you run, keyed by the gateway's own resource URI.
