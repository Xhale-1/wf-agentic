# wf-agentic 0.1
CLI -> Application -> Core + Storage interface -> Filesystem.
Linux CLI. Data defaults to /data (Docker volume); override with WF_DATA.
```sh
wf init "My projects"
wf add / VPN
wf add /VPN Base
wf add /VPN/Base SSH
wf add /VPN/Base Check
wf status /VPN/Base/SSH done
wf depends /VPN/Base/Check /VPN/Base/SSH
wf tree
wf relations
```
Children display in insertion order. Dependencies are explicit and cycle-checked; statuses are manual. Storage is one atomic JSON snapshot with a Linux file lock. Markdown/YAML directory projection is deferred. No-argument bootstrap output is retained for existing CI/CD.
