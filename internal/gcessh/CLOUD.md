# `package gcessh`

**Linux** GCE VMs: append SSH public keys to instance **`ssh-keys`** metadata (and optional local Ed25519 key generation). Uses Compute API `Instances.Get` / `SetMetadata`.

## Types

| Name | JSON fields (for UI) |
|------|----------------------|
| `OperationResult` | `success`, `error`, `linuxUsername`, `publicKeyLine`, `privateKeyPath`, `publicKeyPath` |

## Interfaces

**None** as `type X interface`.

### Callback contract (function type)

```go
saveIdentity func(connectionID, privPath string) error
```

Passed to `GenerateInstallKeyPair` — caller persists private key path (e.g. `SetConnectionSSHIdentity`).

## Functions

| Function | Input | Output |
|----------|-------|--------|
| `NormalizeLinuxUsername(raw string)` | Proposed Linux username | `(string, error)` |
| `NormalizePublicKeyLine(s string)` | Paste of pubkey material | `(one authorized_keys line, error)` |
| `SafeFilename(s string)` | Arbitrary string | Sanitized filename fragment |
| `MergeSSHKeysMetadata(meta *compute.Metadata, username, pubLine string)` | Existing metadata + new `user:key` line | Merged `ssh-keys` body string |
| `InstanceUsesOSLogin(meta *compute.Metadata)` | Instance metadata | `bool` — true if `enable-oslogin` is `true` |
| `InstallPublicKeyOnConnection(ctx, ts, conn, linuxUsername, publicKey string)` | Token, `*appconfig.Favorite` (must be `linux`), user, pubkey | `OperationResult` |
| `GenerateInstallKeyPair(ctx, ts, configDir, conn, linuxUsername, saveIdentity func(...))` | Token, config dir `.../ssh`, favorite, user, callback | `OperationResult` — writes key files, installs pubkey, calls `saveIdentity` |

## Dependencies

`google.golang.org/api/compute/v1`, `golang.org/x/crypto/ssh`, `internal/appconfig`, `internal/gcp` (zone normalize).
