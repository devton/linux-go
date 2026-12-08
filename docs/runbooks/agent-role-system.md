# Runbook: agent role system (linux-go)

1. Read [skills/linux-go/SKILL.md](../../skills/linux-go/SKILL.md) and classify the request with [routing-matrix.md](../../skills/linux-go/reference/routing-matrix.md).
2. Unknown host: take the Surveyor role and run [host-survey.md](host-survey.md).
3. Take the role from [role-contracts.md](../../skills/linux-go/reference/role-contracts.md) that the workflow asks for and load only that contract (`/linux-go <cmd>`).
4. Switch to Reviewer and run [review](../../skills/linux-go/workflows/review/SKILL.md).
5. Installing on a real host, a new capability, eBPF, fanotify or an auditd rule: only with the owner's approval.
