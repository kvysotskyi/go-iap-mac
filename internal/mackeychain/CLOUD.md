# `package mackeychain`

Thin wrappers around macOS `/usr/bin/security` for generic passwords (login keychain).

## Functions

| Function | Input | Output |
|----------|-------|--------|
| `SetGenericPassword(service, account, password string)` | Service name, account key, secret | `error` — deletes then `add-generic-password` |
| `GetGenericPassword(service, account string)` | Service, account | `(string, error)` — `find-generic-password -w` |
| `DeleteGenericPassword(service, account string)` | Service, account | `error` |

## Interfaces

**None.**

## Notes

- Not Keychain Access UI; depends on `security` CLI availability (macOS).
- Errors from `GetGenericPassword` are generic (“password not found”) by design.
