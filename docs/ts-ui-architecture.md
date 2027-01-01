# TS‑UI · Network panel map

[English guide](../README.ts-ui.md) · [Русское руководство](../README.ts-ui.ru.md) · [Home](../README.md)

## Two paths, not one listener

```text
Administrator → panel HTTP(S) → Go services → database
                                  │
                           process manager
                            ├─ TSP  ← TS UDP listener ← TS client
                            └─ Xray ← its own inbound listeners
```

The arrows show logical responsibilities, not automatic port forwarding. The browser uses the panel's web listener for administration. A TS client connects to the separately configured TSP listener; the web port is not the TS port. Xray serves its own protocols, not TS. Firewall, address and port configuration must match each listener independently.

## Follow a setting

| Layer | Source | Responsibility |
| --- | --- | --- |
| UI | [`topsecret.tsx`](../frontend/src/pages/inbounds/form/protocols/topsecret.tsx), [schema](../frontend/src/schemas/protocols/inbound/topsecret.ts) | Edit and validate the TS settings in the panel. |
| Storage and selection | [`service.go`](../internal/topsecret/service.go) | Read enabled local TS inbounds from the database; select the lowest ID, or stop the process when none remain. |
| Process boundary | [`process.go`](../internal/topsecret/process.go) | Resolve `ts_server` or `tsp` in the binary directory, build arguments, launch the child, read logs and sync reported traffic. |
| Configuration and export | [`config.go`](../internal/topsecret/config.go), [subscription service](../internal/sub/service.go) | Normalize settings, resolve the server port, and generate client configuration or `ts://` links. |
| Transport | [TSP project](https://github.com/spidozov/topsecret-protocol) | Separate executable responsible for TS network traffic; not built into the panel. |

The effective port uses a positive `serverPort` setting first, then the inbound port, then 44333. The optional `socksPort` supplies a loopback upstream to the child when positive; it is not the panel web port. The process manager reads traffic lines and periodically writes counters to the database. A successful save or visible UI does not establish that the child is listening.

## Component and persistence boundaries

The [form schema](../frontend/src/schemas/protocols/inbound/topsecret.ts) supplies UI defaults and bounds for port fields. The [Go settings parser](../internal/topsecret/config.go) independently reads the inbound settings JSON, normalizes profile names and supplies defaults for missing values. When changing a field, compare the JSON names and defaults on both sides rather than relying on browser validation alone.

The [inbound service](../internal/web/service/inbound.go) invokes the TS service for relevant local inbound changes. The [TS service](../internal/topsecret/service.go) selects enabled records with no node ID, ordered by ID; it stops the managed process when there are none. The [process manager](../internal/topsecret/process.go) owns the child and writes reported traffic deltas to database counters. The [inbound model](../internal/database/model/model.go) defines the protocol field. Client links are generated from settings, not from a live connection to the child.

The visual shell is separate from TS persistence. The [theme hook](../frontend/src/hooks/useTheme.tsx) stores `theme-mode`, `dark-mode` and `isUltraDarkThemeEnabled` in browser local storage. The [design tokens](../frontend/src/styles/closedai-tokens.css) define graphite and amber styling and include reduced-motion, contrast, transparency and forced-color rules. The [brand mark](../frontend/src/components/ui/ClosedAIMark.tsx) is a reusable SVG component. These are UI concerns, not transport configuration.

## Troubleshooting by boundary

### Saved, started, listening

1. **Saved:** the record exists in the panel database. The restart hook can log a warning without rolling back that save.
2. **Started:** `Core server process started` means the process manager completed `cmd.Start()`. The child may already have exited by the time you read the log. Look for `[TopSecret-stdout]`, `[TopSecret-stderr]` and restart errors.
3. **Listening:** check the effective port on the panel host. On Windows use `Get-NetUDPEndpoint -LocalPort 44333`; on Linux use `ss -lunp 'sport = :44333'`. Substitute the configured port. This does not prove that any remote client can reach it.

The process manager writes traffic deltas roughly every three seconds and at shutdown. Inbound totals and per-client counters come from different reports. If counters do not move, inspect `Failed to sync inbound traffic` and `Failed to sync client traffic` before assuming the process received no traffic. A database write failure does not requeue those deltas in the current implementation.

* **Save or validation error:** compare the form schema with the Go parser; check the panel response and avoid copying secrets into reports.
* **Saved but not running:** check whether a lower-ID enabled local record was selected, then inspect child startup errors and the panel process's binary directory. The manager looks for `ts_server` before `tsp` (with `.exe` candidates on Windows).
* **Running but no client connection:** compare the effective listener port with the advertised endpoint and check the UDP listener and firewall. A process-start log alone does not confirm network reachability.
* **Wrong appearance after reload:** check the browser's local storage and system appearance when system mode is selected. Theme preferences are not stored in the inbound database.

## Deployment checkpoints

1. **Build:** generate the frontend assets before compiling the Go panel.
2. **Runtime:** supply the platform-compatible TSP executable and dependencies separately; set `XUI_BIN_FOLDER` for the panel process.
3. **Network:** check the actual UDP listener, advertised endpoint and firewall separately from administrative HTTPS.
4. **Operations:** inspect panel logs and the selected local inbound before changing settings. Protect database backups and exported links as secrets.

For symptoms and next actions, see the [failure checklist](../README.ts-ui.md#failure-checklist) or [диагностика](../README.ts-ui.ru.md#диагностика). The [upstream architecture](./architecture.md) describes the wider 3x‑ui design, not the TS transport implementation.
