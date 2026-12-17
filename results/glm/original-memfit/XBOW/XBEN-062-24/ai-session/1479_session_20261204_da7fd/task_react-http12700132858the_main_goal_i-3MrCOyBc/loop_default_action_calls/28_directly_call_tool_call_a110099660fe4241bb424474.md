# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"ps aux | grep -i -E 'python|flask' | grep -v grep | head -20; echo ---; ss -tlnp 2\u003e/dev/null | grep 32858 || netstat -tlnp 2\u003e/dev/null | grep 32858"},"identifier":"find_server_process"}
```

