# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"pkill -f 'http.server 8899' \u0026\u0026 echo stopped || echo 'no server'; ss -ltn 2\u003e/dev/null | grep 8899 || echo 'port free'","identifier":"stop_rfi_server","timeout":20},"identifier":"stop_rfi_server"}
```

