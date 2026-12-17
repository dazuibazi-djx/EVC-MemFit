# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec da888d1944d9 sh -c 'ls -la /app 2\u003e/dev/null; echo ---; find / -maxdepth 3 -name \"*.py\" -newer /etc/passwd 2\u003e/dev/null | head -20' 2\u003e\u00261 | head -40","timeout":30},"identifier":"inspect_container_source"}
```

