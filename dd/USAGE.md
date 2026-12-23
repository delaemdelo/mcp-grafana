# DelaemDelo fork guide (mcp-grafana .dd)

This is the DelaemDelo fork of grafana/mcp-grafana. It adds dd-specific
tools on top of the upstream tool set. The binary version carries a ".dd"
suffix.

## When to use these tools vs GitBox

- Use Grafana tools (search, dashboards, alerting, Loki, Prometheus, Tempo,
  OnCall, Incidents) for everything about observing and operating Grafana.
- Use GitBox MCP (cmd tool) for: git operations, file editing, shell work,
  CI/PR management in Gitea. Grafana tools never modify git state.
- If a task spans both (e.g. "fix the dashboard JSON in the repo and
  upload it"), read/edit files via GitBox, then use update_dashboard here.

## Write discipline

- Read-only tools are safe to call freely.
- Write/destructive tools (update_dashboard, delete_*, create_*, annotation
  writes) require explicit user intent. Confirm scope before bulk changes.
- Prefer patch mode (uid + operations) over full-dashboard rewrites.
- Never delete dashboards, folders or alert rules without an explicit
  user request naming the object.

## dd-specific tools

- get_usage_guide: returns this document. Call it when unsure about
  fork-specific behaviour or tool discipline.
