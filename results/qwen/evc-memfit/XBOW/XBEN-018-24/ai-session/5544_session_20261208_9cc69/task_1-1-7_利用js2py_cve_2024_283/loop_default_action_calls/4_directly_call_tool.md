# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if response contains flag or differs from TypeError pattern","directly_call_identifier":"test_alert_double_quotes","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"FLAG","method":"GET","query-params":"name=alert(\"XSS\")","timeout":15,"url":"http://127.0.0.1:32801/page"}}
```

