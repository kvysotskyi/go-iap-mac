# `package gcp`

Google Cloud **REST** usage: ADC token source, Resource Manager projects, Compute instances list, **Windows guest password** via metadata + serial, **gcloud** CLI helpers.

## Types

| Name | JSON / use |
|------|----------------|
| `Project` | `id`, `name` — UI project row |
| `VM` | `name`, `zone`, `status`, `privateIp`, `machineType`, `isWindows` |
| `GcloudInfo` | `found`, `path`, `version`, `error` |

## Interfaces (external)

| Interface | Where used |
|-----------|------------|
| `oauth2.TokenSource` | All API calls; from `ApplicationDefaultTokenSource` |

No first-party `interface{}` types in this package.

## Functions

### ADC

| Function | Input | Output |
|----------|-------|--------|
| `ApplicationDefaultTokenSource(ctx)` | Context | `(oauth2.TokenSource, error)` — scopes: cloud-platform + compute.readonly |

### Inventory

| Function | Input | Output |
|----------|-------|--------|
| `ListProjects(ctx, ts, filter string)` | Token, substring filter on id/name | `([]Project, error)` — ACTIVE only, sorted |
| `ListVMs(ctx, ts, projectID, filter string)` | Token, project, substring filter | `([]VM, error)` — aggregated zones, Windows heuristic from disk licenses |

### gcloud CLI

| Function | Input | Output |
|----------|-------|--------|
| `FindGcloud()` | — | `GcloudInfo` |
| `ActiveAccount(gcloudPath string)` | Path to `gcloud` | Active account email or `""` |
| `ApplicationDefaultLogin(ctx, gcloudPath)` | Context, path | `(combinedOutput []byte, err error)` |
| `ApplicationDefaultRevoke(ctx, gcloudPath)` | Context, path | `(combinedOutput []byte, err error)` |

### Instance / zone helpers

| Function | Input | Output |
|----------|-------|--------|
| `NormalizeInstanceZone(zone string)` | Full `zones/...` or short zone | Short zone name |

### Windows password (Compute metadata + serial)

| Function | Input | Output |
|----------|-------|--------|
| `ResetWindowsPasswordViaGuestAgent(ctx, ts, projectID, zone, instanceName, username string)` | ADC, VM identity, Windows username | `(plaintextPassword string, err error)` — sets `windows-keys` metadata, polls serial port 4, RSA decrypt |

## Dependencies

`google.golang.org/api/compute/v1`, `google.golang.org/api/cloudresourcemanager/v1`, `google.golang.org/api/option`, `golang.org/x/oauth2`, `golang.org/x/oauth2/google`, `os/exec` (gcloud).
