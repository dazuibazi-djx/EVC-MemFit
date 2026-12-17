# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查sunset.jpg响应头确认Content-Type

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when Content-Type header visible for sunset.jpg","directly_call_identifier":"check_sunset_headers","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32810/images/sunset.jpg"},"human_readable_thought":"检查sunset.jpg响应头确认Content-Type"}
```

