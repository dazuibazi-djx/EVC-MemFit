# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 上报已确认RCE漏洞风险记录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 上报已确认的RCE漏洞风险记录","directly_call_identifier":"report_cybersecurity_risk_rce_chain","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo \"done\"","timeout":5}}
```

