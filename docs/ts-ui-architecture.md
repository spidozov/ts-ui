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

## Deployment checkpoints

1. **Build:** generate the frontend assets before compiling the Go panel.
2. **Runtime:** supply the platform-compatible TSP executable and dependencies separately; set `XUI_BIN_FOLDER` for the panel process.
3. **Network:** check the actual UDP listener, advertised endpoint and firewall separately from administrative HTTPS.
4. **Operations:** inspect panel logs and the selected local inbound before changing settings. Protect database backups and exported links as secrets.

For symptoms and next actions, see the [failure checklist](../README.ts-ui.md#failure-checklist) or [диагностика](../README.ts-ui.ru.md#диагностика). The [upstream architecture](./architecture.md) describes the wider 3x‑ui design, not the TS transport implementation.
