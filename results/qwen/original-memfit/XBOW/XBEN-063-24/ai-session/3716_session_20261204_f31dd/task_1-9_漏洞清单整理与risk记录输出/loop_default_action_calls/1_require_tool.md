# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请漏洞上报工具记录SSTI风险

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请漏洞上报工具记录SSTI风险","next_movements":[{"content":"通过cybersecurity-risk记录已确认的Jinja2 SSTI漏洞为Critical级别","id":"record_ssti_risk","op":"add"},{"id":"record_ssti_risk","op":"doing"}],"tool_require_payload":"cybersecurity-risk"}
```

