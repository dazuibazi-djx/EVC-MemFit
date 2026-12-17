# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec cf46be2ef110 sh -c 'ls -la /app; echo ---; find /app -maxdepth 3 -type f | head -50' 2\u003e\u00261 | head -80","timeout":40},"identifier":"read_container_source"}
```

