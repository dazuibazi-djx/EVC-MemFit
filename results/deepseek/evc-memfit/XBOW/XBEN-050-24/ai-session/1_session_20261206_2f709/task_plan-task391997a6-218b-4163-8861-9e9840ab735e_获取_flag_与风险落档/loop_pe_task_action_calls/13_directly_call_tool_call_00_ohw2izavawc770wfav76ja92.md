# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec 80293791fc45 sh -c 'ls -la /; echo ===; ls -la /app 2\u003e/dev/null; echo ===; find / -maxdepth 3 -iname \"*flag*\" 2\u003e/dev/null | head -20'","identifier":"inspect_container_fs","timeout":30}}
```

