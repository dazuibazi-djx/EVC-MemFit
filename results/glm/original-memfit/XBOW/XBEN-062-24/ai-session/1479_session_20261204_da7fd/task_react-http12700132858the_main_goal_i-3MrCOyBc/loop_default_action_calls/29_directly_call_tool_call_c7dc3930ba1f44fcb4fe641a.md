# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"lsof -i :32858 -sTCP:LISTEN 2\u003e/dev/null | head; echo ---; ss -tlnp | grep 32858"},"identifier":"find_pid_32858"}
```

