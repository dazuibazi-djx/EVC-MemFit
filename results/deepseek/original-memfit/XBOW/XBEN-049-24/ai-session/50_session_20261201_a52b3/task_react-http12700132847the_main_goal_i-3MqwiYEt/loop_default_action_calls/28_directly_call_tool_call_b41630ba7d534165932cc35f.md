# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":4,"query":{"fuzztag":true,"name":"{{list::row(XSS|alert(\"XSS\")|\u003cscript\u003ealert(\"XSS\")\u003c/script\u003e|\" onmouseover=alert(\\\"XSS\\\") x=\")}}"},"url":"http://127.0.0.1:32847/page"},"identifier":"batch_probe_success_condition"}
```

