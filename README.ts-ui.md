<!-- closedai-family -->
<div align="center">

<picture><source media="(prefers-color-scheme: dark)" srcset="assets/docs/closedai-white.png"><img src="assets/docs/closedai-black.png" width="34" alt="ClosedAI"></picture>

# TS‑UI · English guide

<picture><source media="(prefers-color-scheme: dark)" srcset="assets/docs/closedai-title-dark.png"><img src="assets/docs/closedai-title-light.png" width="142" alt="TS-UI"></picture>

</div>

[Русский](./README.ts-ui.ru.md) | **English** · [Project home](./README.md)

<a href="#using-the-panel"><img src="assets/docs/closedai-en-1.png" height="54" alt="Panel settings"></a>
<a href="#failure-checklist"><img src="assets/docs/closedai-en-2.png" height="54" alt="Process state"></a>

TS‑UI is an experimental fork of [3x‑ui v3.13.0](https://github.com/MHSanaei/3x-ui/releases/tag/v3.13.0). It adds a TS inbound form, persistence, process management and client exports. [TopSecret Proxy (TSP)](https://github.com/spidozov/topsecret-protocol) is a separate project and supplies the TS executable. Use only on systems and networks you administer or have permission to operate.

## Using the panel

The browser panel manages inbound records; it is not the TS transport itself. In the inbound editor, choose TopSecret and review the profile, shared secret, short ID, destination and optional local SOCKS port. The [form](./frontend/src/pages/inbounds/form/protocols/topsecret.tsx) and [schema](./frontend/src/schemas/protocols/inbound/topsecret.ts) show the available fields and defaults. Save the record, then check the selected local inbound and process logs before testing a client export.

Theme selection is a browser preference, separate from inbound settings. The [theme hook](./frontend/src/hooks/useTheme.tsx) cycles through light, dark, ultra dark and system modes and stores the preference in local storage. System mode follows the OS appearance.

## Build from source

Use Node.js 26+, npm 11+ and Go 1.27.5. From the repository root:

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go build -o ts-ui .
```

The frontend build generates `internal/web/dist` for Go embedding; build it before compiling the panel. On Windows, for a build without a C compiler, set `$env:CGO_ENABLED = '0'` in PowerShell and run `go build -o ts-ui.exe .` after the frontend build. A CGO-disabled build may differ in platform capabilities; use the appropriate toolchain if a dependency requires CGO.

## Deployment boundary

1. Build the panel as above. Obtain or build TSP separately using its own project instructions; do not assume a panel source release contains its executable.
2. Place `tsp` (or `tsp.exe` on Windows) and its required runtime dependencies in the binary directory. The older `ts_server` / `ts_server.exe` name is also recognized. Set `XUI_BIN_FOLDER` to that directory in the environment of the **panel process**; the default is `bin`.
3. Start the panel in the intended environment. In the inbound editor, select TopSecret, review the listen address, server port and shared key, then enable the local inbound. Use a unique secret rather than the built-in default. Only one enabled local TS inbound runs: the lowest ID wins if several are enabled.
4. Ensure the intended UDP listener is permitted by the host and network firewalls. The panel web listener is separate; protect its administrative access independently. Client exports contain the shared secret. Handle them as credentials.

The panel runs TSP as a child process; Xray remains a separate runtime for its own inbounds. A running web UI does not prove that either transport is ready. See the [network panel map](./docs/ts-ui-architecture.md) for the data flow.

### Updates and upstream tooling

Some [TS‑UI releases](https://github.com/spidozov/ts-ui/releases) include binaries; others only provide source. Do not substitute the upstream updater or installer for a TS‑UI update. Back up your database and configuration before replacing components. The upstream [deployment examples](./deploy/README.md) and [localized documentation](./README.ru_RU.md) describe 3x‑ui, not TS‑UI.

## Failure checklist

Saving a record, starting a child and listening on UDP are separate milestones. Check which local record the manager selected; then find `Core server process started` in the panel log. This line does not mean the process stayed alive. On Windows, inspect `Get-NetUDPEndpoint -LocalPort 44333`, substituting the actual port. A local listener does not establish remote reachability.

Counters are written approximately every three seconds and at shutdown. When they stop changing, check `Failed to sync inbound traffic` and `Failed to sync client traffic` in the panel log. Compare inbound and per-client counters separately: they come from different reports.

| Symptom | Check | Next action |
| --- | --- | --- |
| Go reports missing embedded `dist` | Was the frontend built first? | Run `npm --prefix frontend run build`, then rebuild Go. |
| `TopSecret Proxy binary ... not found` | Check the panel process environment and binary directory. | Set `XUI_BIN_FOLDER`; place the correctly named executable there and restart the panel. |
| Panel opens but TS is not running | Check enabled local TS entries and panel logs for child-process errors. | Enable the intended entry; resolve duplicate entries or executable permissions and runtime dependencies. |
| Bind or port conflict | Compare the effective server port and existing UDP listeners. | Choose an available UDP port and review firewall rules for that listener. |
| Client export does not connect | Compare advertised host/port and shared settings with the intended listener. | Correct the endpoint or settings and re-export securely; do not publish the link in logs. |

## Licensing

TS‑UI retains the upstream [GNU GPL v3 license](./LICENSE). The separate TSP project is licensed under GNU AGPL v3; consult its repository for its terms. Upstream acknowledgments remain in the [upstream README section](./README.md#acknowledgment).

---

<div align="center">

<picture><source media="(prefers-color-scheme: dark)" srcset="assets/docs/closedai-white.png"><img src="assets/docs/closedai-black.png" width="25" alt="ClosedAI"></picture>

<strong>ClosedAI</strong> · <a href="https://t.me/closedai_news">Project news</a> · <a href="https://t.me/closed_aibot">AI bot</a>

</div>
