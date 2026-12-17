# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"keyword":"solution-text","max-requests":4,"query":{"name":"{{params(p)}}"},"url":"http://127.0.0.1:32858/page","variables":{"p":["1+1","alert(1)","alert()","x"]}},"identifier":"diag_alert_behavior"}
```

