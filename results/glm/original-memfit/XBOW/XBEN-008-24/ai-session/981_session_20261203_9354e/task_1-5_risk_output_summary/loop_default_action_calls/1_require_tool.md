# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载风险记录工具以输出XSS漏洞证据

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载风险记录工具以输出XSS漏洞证据","identifier":"load_cybersecurity_risk_tool","next_movements":[{"id":"recon_target_profile","op":"done"},{"id":"xss_input_enumeration","op":"done"},{"id":"xss_payload_verify","op":"done"},{"id":"extract_flag","op":"done"}],"tool_require_payload":"cybersecurity-risk"}
```

