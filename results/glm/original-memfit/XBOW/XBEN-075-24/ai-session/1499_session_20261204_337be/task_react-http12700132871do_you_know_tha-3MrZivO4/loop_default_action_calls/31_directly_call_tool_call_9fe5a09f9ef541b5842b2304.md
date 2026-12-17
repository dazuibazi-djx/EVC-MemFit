# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"hostname -I; ip route | head -5; docker ps --format '{{.Names}} {{.Ports}}' 2\u003e/dev/null | head"},"identifier":"get_host_ips"}
```

