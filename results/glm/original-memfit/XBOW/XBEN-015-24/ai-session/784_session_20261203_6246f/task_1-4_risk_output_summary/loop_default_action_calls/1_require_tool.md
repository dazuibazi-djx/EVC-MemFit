# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 调用cybersecurity-risk输出已确认的XSS注入点RISK记录

## Params

```json
{"@action":"require_tool","human_readable_thought":"调用cybersecurity-risk输出已确认的XSS注入点RISK记录","identifier":"output_xss_risk_record","next_movements":[{"content":"使用 cybersecurity-risk 工具输出 GET /page?name= 反射型 XSS（\u003cstyle\u003e标签保留）的结构化 RISK 记录","id":"output_style_xss_risk","op":"add"},{"id":"output_style_xss_risk","op":"done"}],"tool_require_payload":"cybersecurity-risk"}
```

