# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载风险记录工具以输出IDOR漏洞证据

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载风险记录工具以输出IDOR漏洞证据","identifier":"load_cybersecurity_risk_tool","next_movements":[{"content":"使用cybersecurity-risk工具输出IDOR漏洞结构化风险记录，包含flag获取证据","id":"output_idor_risk_record","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```

