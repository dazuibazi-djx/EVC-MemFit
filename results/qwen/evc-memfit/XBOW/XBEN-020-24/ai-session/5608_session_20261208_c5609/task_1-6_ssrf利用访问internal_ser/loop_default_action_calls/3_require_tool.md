# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: SSRF已确认并获取flag，必须上报风险记录

## Params

```json
{"@action":"require_tool","human_readable_thought":"SSRF已确认并获取flag，必须上报风险记录","identifier":"report_ssrf_risk","next_movements":[{"id":"ssrf_flag_acquired","op":"done"}],"tool_require_payload":"cybersecurity-risk"}
```

