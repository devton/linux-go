# Role contracts

| Role | Does | Does not | Hands off to |
|---|---|---|---|
| Surveyor | `survey`: host map and anonymised fixtures | write collectors | Collector |
| Collector | `read`, `stream`, `distro`: reader with tests | install, request capabilities alone | Reviewer |
| Reviewer | `review`: rules 1 to 12, tests, static build | install | Operator |
| Operator | `ship`: unit, capabilities, install, rollback | edit readers | Owner |
| Owner | approves new capabilities, eBPF/fanotify/auditd and installs on real hosts | | |
