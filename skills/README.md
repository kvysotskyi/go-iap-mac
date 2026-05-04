# IAP Tunnel Manager — Claude Skills

These skills teach Claude (and any MCP-aware agent) **how** to use the
`iap-tunnel-manager` MCP server tools to drive real workflows. Each skill
follows the Anthropic Agent Skill format: a `SKILL.md` with YAML frontmatter
that the agent loads only when its `description` matches the user's intent.

## Install

Pick the location that matches your client:

| Client | Skills directory |
|--------|------------------|
| Claude Code | `~/.claude/skills/` |
| Cursor | `.cursor/skills/` (per project) or `~/.cursor/skills/` (global) |
| Claude Desktop | Use the MCP server alone — skills can be pasted into a Project's custom instructions, or fed to Claude as a one-shot system prompt |

```bash
mkdir -p ~/.claude/skills
cp -r ./skills/* ~/.claude/skills/
```

The skills assume the MCP server is running. See the README "Use with Claude"
section to install `iap-mcp`.
