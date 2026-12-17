# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec b82a3ce3d5ac sh -c 'ls -la / ; echo ---; ls -la /app 2\u003e/dev/null; echo ---; find / -maxdepth 3 -name \"*.py\" -newer /etc/hostname 2\u003e/dev/null | head -30' 2\u003e\u00261 | head -60","timeout":30},"identifier":"list_container_fs"}
```

