# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: RCE已达成，立即上报SSRF+eval任意代码执行风险留档

## Params

```json
{"@action":"require_tool","human_readable_thought":"RCE已达成，立即上报SSRF+eval任意代码执行风险留档","next_movements":[{"content":"用 cybersecurity-risk 上报 SSRF+eval 任意代码执行链（/api/set?url= → flask_app /app eval），写入 flag 证据","id":"report_rce_risk","op":"doing"},{"id":"probe_app_root_paths","op":"delete"}],"tool_require_payload":"cybersecurity-risk"}
```

