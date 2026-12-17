# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 输出已确认XSS漏洞的结构化风险记录

## Params

```json
{"@action":"require_tool","human_readable_thought":"输出已确认XSS漏洞的结构化风险记录","identifier":"output_xss_risk_record","next_movements":[{"content":"使用cybersecurity-risk工具输出XSS漏洞结构化记录，包含WAF绕过payload与HTTP证据","id":"output_cybersecurity_risk","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```

