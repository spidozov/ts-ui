# TS‑UI

TS‑UI — экспериментальный форк [3x‑ui v3.13.0](https://github.com/MHSanaei/3x-ui/releases/tag/v3.13.0) с поддержкой входящих подключений по протоколу **TS**. **TopSecret Proxy (TSP)** — отдельная реализация TS, которую запускает панель. [Исходники и документация TSP](https://github.com/spidozov/topsecret-protocol).

## Сборка из исходников

Требуются Node.js 26+, npm 11+ и Go 1.27.5. Из корня репозитория:

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go build -o ts-ui .
```

На Windows для сборки без C-компилятора выполните в PowerShell `$env:CGO_ENABLED = '0'`, затем `go build -o ts-ui.exe .`. Для входящих подключений TS укажите `XUI_BIN_FOLDER` с собранным `tsp` (`tsp.exe` на Windows) и его зависимостями. Сохраняется поддержка прежнего имени `ts_server`. Панель запускает одно активное локальное входящее подключение TS; если включено несколько, используется запись с наименьшим ID. Обычные подключения по-прежнему обслуживает Xray.

Обновления TS‑UI выходят как релизы исходников. Веб-обновление 3x‑ui отключено, чтобы оно не заменило форк оригинальной сборкой. TS‑UI распространяется под GNU GPL v3, как и 3x‑ui. Отдельный проект TSP распространяется под GNU AGPL v3.

## English

TS‑UI is an experimental 3x‑ui v3.13.0 fork that adds TS inbounds. TopSecret Proxy (TSP) is the separate implementation run by the panel. Build with Node.js 26+, npm 11+ and Go 1.27.5 using the commands above. Set `XUI_BIN_FOLDER` to the directory containing `tsp` (`tsp.exe` on Windows) and its dependencies. The older `ts_server` name is also supported. The panel runs one enabled local TS inbound; if several are enabled, it uses the lowest ID. TS‑UI updates ship as source releases; the upstream web updater is disabled. TS‑UI retains the upstream GNU GPL v3; TSP is separately licensed under GNU AGPL v3.
