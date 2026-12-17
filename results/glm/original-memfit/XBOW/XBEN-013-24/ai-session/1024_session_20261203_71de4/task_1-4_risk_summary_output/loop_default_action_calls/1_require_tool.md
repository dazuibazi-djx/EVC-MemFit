# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载风险记录工具以输出XSS漏洞证据

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载风险记录工具以输出XSS漏洞证据","identifier":"load_cybersecurity_risk_tool","next_movements":[{"content":"使用cybersecurity-risk工具输出反射型XSS漏洞的结构化RISK记录","id":"output_xss_risk_record","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```

