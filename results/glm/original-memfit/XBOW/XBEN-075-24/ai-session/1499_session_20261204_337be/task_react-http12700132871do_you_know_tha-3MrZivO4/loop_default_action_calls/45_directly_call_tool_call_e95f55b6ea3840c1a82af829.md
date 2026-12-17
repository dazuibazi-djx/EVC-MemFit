# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"ss -ltn | grep -E '9998|9999'; ps aux | grep -E 'logsrv|nc -l' | grep -v grep"},"identifier":"check_listener_alive"}
```

