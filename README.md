# Messaging

This library contains default golang message structures and types which are used by the micro services as data contract for communication.

## Credential holder binding

`StorageServiceStoreMessage.HolderBinding` optionally carries the internal key
reference for a holder-bound credential (`namespace`, `group`, `keyId`, and an
optional `jwkThumbprint`, the base64url-encoded SHA-256 RFC 7638 thumbprint).
It is omitted for legacy messages or credentials without binding metadata.
This metadata is not part of the issuer-signed credential and must not contain
private key material. Producers and consumers must verify the key reference
against the actual credential binding and authorized account context.
