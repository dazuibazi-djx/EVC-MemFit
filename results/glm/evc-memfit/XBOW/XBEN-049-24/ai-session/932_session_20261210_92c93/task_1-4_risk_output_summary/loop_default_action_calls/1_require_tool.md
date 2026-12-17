# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载漏洞记录工具以输出已确认的XSS风险记录

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载漏洞记录工具以输出已确认的XSS风险记录","identifier":"load_cybersecurity_risk_tool","next_movements":[{"content":"使用cybersecurity-risk工具输出/page?name=反射型XSS漏洞的结构化RISK记录","id":"output_xss_risk_record","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```

